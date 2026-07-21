#define PY_SSIZE_T_CLEAN
#include <Python.h>
#include <stdlib.h>
#include <string.h>
#include "libdpsl.h"

static PyObject* PlatformError;
static PyObject* PlatformShutdownError;

static int import_metadata_func_py_to_c(
    void* opaque, char* func_name, char** result_bytes, int* result_len
);

static PyObject* py_transpile(PyObject* self, PyObject* args) {
    const char* source;
    PyObject* import_metadata;
    char* result = NULL;
    char* error = NULL;
    int ok;
    PyObject* py_result;

    if (!PyArg_ParseTuple(args, "sO", &source, &import_metadata)) {
        return NULL;
    }

    Py_INCREF(import_metadata);

    Py_BEGIN_ALLOW_THREADS
    ok = DSTranspilePython(
        (char*)source, import_metadata_func_py_to_c,
        (void*)import_metadata, &result, &error
    );
    Py_END_ALLOW_THREADS

    Py_DECREF(import_metadata);

    if (!ok) {
        PyErr_SetString(PlatformError, error);
        free(error);
        return NULL;
    }

    py_result = PyUnicode_FromString(result);
    free(result);
    return py_result;
}

static int import_metadata_func_py_to_c(
    void* opaque,
    char* func_name,
    char** result_bytes,
    int* result_len
) {
    PyGILState_STATE gstate = PyGILState_Ensure();

    PyObject* import_metadata = (PyObject*)opaque;
    PyObject* result = PyObject_CallFunction(import_metadata, "s", func_name);
    if (result == NULL) {
        PyErr_Clear();
        *result_bytes = NULL;
        *result_len = 0;
        PyGILState_Release(gstate);
        return 0;
    }

    char* buf;
    Py_ssize_t len;

    if (PyBytes_AsStringAndSize(result, &buf, &len) < 0) {
        PyErr_Clear();
        Py_DECREF(result);
        *result_bytes = NULL;
        *result_len = 0;
        PyGILState_Release(gstate);
        return 0;
    }

    *result_bytes = (char*)malloc(len);
    if (*result_bytes == NULL) {
        Py_DECREF(result);
        *result_len = 0;
        PyGILState_Release(gstate);
        return 0;
    }
    memcpy(*result_bytes, buf, len);
    *result_len = (int)len;

    Py_DECREF(result);
    PyGILState_Release(gstate);
    return 1;
}

static PyObject* py_new_postgres(PyObject* self, PyObject* args) {
    uint64_t id;
    const char* dburl;
    const char* addr;
    uint64_t interval;
    uint64_t timer_res;
    uint64_t limit;
    uint64_t handle;
    char* error = NULL;
    int ok;

    if (!PyArg_ParseTuple(args, "KssKKK", &id, &dburl, &addr, &interval,
                          &timer_res, &limit)) {
        return NULL;
    }

    Py_BEGIN_ALLOW_THREADS
    ok = DSNewPostgres(id, (char*)dburl, (char*)addr, interval, timer_res,
                       limit, &handle, &error);
    Py_END_ALLOW_THREADS

    if (!ok) {
        PyErr_SetString(PlatformError, error);
        free(error);
        return NULL;
    }

    return PyLong_FromUnsignedLongLong(handle);
}

static PyObject* py_spawn_inspector(PyObject* self, PyObject* args) {
    uint64_t platform_handle;
    const char* addr;
    uint64_t cancel_handle;
    char* error = NULL;
    int ok;

    if (!PyArg_ParseTuple(args, "Ks", &platform_handle, &addr)) {
        return NULL;
    }

    Py_BEGIN_ALLOW_THREADS
    ok = DSSpawnInspector(platform_handle, (char*)addr, &cancel_handle, &error);
    Py_END_ALLOW_THREADS

    if (!ok) {
        PyErr_SetString(PlatformError, error);
        free(error);
        return NULL;
    }

    return PyLong_FromUnsignedLongLong(cancel_handle);
}

static int spawn_child_fn_py_to_c(
    void* opaque,
    char* name,
    char* program,
    char* args_data,
    int args_len,
    uint64_t txn_id,
    char** err_out
);

static PyObject* py_platform_listen(PyObject* self, PyObject* args) {
    uint64_t platform_handle;
    uint64_t parallelism;
    PyObject* spawn_child_fn;
    uint64_t listen_handle;
    char* error = NULL;
    int ok;

    if (!PyArg_ParseTuple(args, "KKO", &platform_handle, &parallelism,
                          &spawn_child_fn)) {
        return NULL;
    }

    Py_INCREF(spawn_child_fn);

    Py_BEGIN_ALLOW_THREADS
    ok = DSPlatformListen(platform_handle, parallelism,
                          spawn_child_fn_py_to_c, (void*)spawn_child_fn,
                          &listen_handle, &error);
    Py_END_ALLOW_THREADS

    if (!ok) {
        Py_DECREF(spawn_child_fn);
        PyErr_SetString(PlatformError, error);
        free(error);
        return NULL;
    }

    return PyLong_FromUnsignedLongLong(listen_handle);
}



static PyObject* py_platform_allocate(PyObject* self, PyObject* args) {
    uint64_t platform_handle;
    uint64_t alloc_id;
    char* error = NULL;
    int ok;

    if (!PyArg_ParseTuple(args, "K", &platform_handle)) {
        return NULL;
    }

    Py_BEGIN_ALLOW_THREADS
    ok = DSPlatformAllocate(platform_handle, &alloc_id, &error);
    Py_END_ALLOW_THREADS

    if (!ok) {
        PyErr_SetString(PlatformError, error);
        free(error);
        return NULL;
    }

    return PyLong_FromUnsignedLongLong(alloc_id);
}


static PyObject* py_platform_spawn(PyObject* self, PyObject* args) {
    uint64_t platform_handle;
    const char* pc_bytes;
    Py_ssize_t pc_len;
    const char* line_bytes;
    Py_ssize_t line_len;
    const char* tick_bytes;
    Py_ssize_t tick_len;
    const char* program_bytes;
    Py_ssize_t program_len;
    const char* source_bytes;
    Py_ssize_t source_len;
    const char* context_bytes;
    Py_ssize_t context_len;
    const char* events_bytes;
    Py_ssize_t events_len;
    const char* err_msg;
    const char* name;
    const char* lang;
    uint64_t alloc_id;
    PyObject* txn_id_obj;
    uint64_t id;
    int exists;
    char* error = NULL;
    int ok;

    if (!PyArg_ParseTuple(args, "Ky#y#y#y#y#y#y#sssKO", &platform_handle,
                          &pc_bytes, &pc_len, &line_bytes, &line_len,
                          &tick_bytes, &tick_len, &program_bytes, &program_len,
                          &source_bytes, &source_len, &context_bytes,
                          &context_len, &events_bytes, &events_len,
                          &err_msg, &name, &lang, &alloc_id, &txn_id_obj)) {
        return NULL;
    }

    uint64_t txn_id;
    uint64_t* txn_id_ptr = NULL;
    if (txn_id_obj != Py_None) {
        txn_id = PyLong_AsUnsignedLongLong(txn_id_obj);
        if (PyErr_Occurred()) return NULL;
        txn_id_ptr = &txn_id;
    }

    Py_BEGIN_ALLOW_THREADS
    ok = DSPlatformSpawn(platform_handle, (char*)pc_bytes, (int)pc_len,
                          (char*)line_bytes, (int)line_len, (char*)tick_bytes,
                          (int)tick_len, (char*)program_bytes,
                          (int)program_len, (char*)source_bytes,
                          (int)source_len, (char*)context_bytes,
                          (int)context_len, (char*)events_bytes,
                          (int)events_len, (char*)err_msg, (char*)name,
                          (char*)lang, alloc_id, txn_id_ptr,
                          &id, &exists, &error);
    Py_END_ALLOW_THREADS

    if (!ok) {
        PyErr_SetString(PlatformError, error);
        free(error);
        return NULL;
    }

    return Py_BuildValue("(Ki)", id, exists);
}

static int spawn_child_fn_py_to_c(
    void* opaque,
    char* name,
    char* program,
    char* args_data,
    int args_len,
    uint64_t txn_id,
    char** err_out
) {
    PyGILState_STATE gstate = PyGILState_Ensure();

    PyObject* spawn_child_fn = (PyObject*)opaque;

    PyObject* py_args_bytes = NULL;
    if (args_data != NULL && args_len > 0) {
        py_args_bytes = PyBytes_FromStringAndSize(args_data, args_len);
    } else {
        py_args_bytes = PyBytes_FromStringAndSize("", 0);
    }

    PyObject* result = PyObject_CallFunction(
        spawn_child_fn, "ssOK",
        name, program, py_args_bytes,
        (unsigned long long)txn_id
    );

    Py_DECREF(py_args_bytes);

    if (result == NULL) {
        PyObject *ptype, *pvalue, *ptraceback;
        PyErr_Fetch(&ptype, &pvalue, &ptraceback);

        if (pvalue != NULL) {
            PyObject* str = PyObject_Str(pvalue);

            if (str != NULL) {
                const char* msg = PyUnicode_AsUTF8(str);
                *err_out = strdup(msg);
                Py_DECREF(str);
            } else {
                *err_out = strdup("unknown fork error");
            }

        } else {
            *err_out = strdup("unknown fork error");
        }

        Py_XDECREF(ptype);
        Py_XDECREF(pvalue);
        Py_XDECREF(ptraceback);
        PyGILState_Release(gstate);
        return 0;
    }

    Py_DECREF(result);
    PyGILState_Release(gstate);
    return 1;
}

static PyObject* py_platform_update(PyObject* self, PyObject* args) {
    uint64_t platform_handle;
    const char* notification_bytes;
    Py_ssize_t notification_len;
    uint64_t isolate_id;
    const char* pc_bytes;
    Py_ssize_t pc_len;
    const char* line_bytes;
    Py_ssize_t line_len;
    const char* tick_bytes;
    Py_ssize_t tick_len;
    const char* program_bytes;
    Py_ssize_t program_len;
    const char* source_bytes;
    Py_ssize_t source_len;
    const char* context_bytes;
    Py_ssize_t context_len;
    const char* events_bytes;
    Py_ssize_t events_len;
    const char* err_msg;
    uint64_t txn_id;
    char* error = NULL;
    int ok;

    if (!PyArg_ParseTuple(args, "Ky#Ky#y#y#y#y#y#y#s", &platform_handle,
                          &notification_bytes, &notification_len,
                          &isolate_id, &pc_bytes, &pc_len, &line_bytes,
                          &line_len, &tick_bytes, &tick_len, &program_bytes,
                          &program_len, &source_bytes, &source_len,
                          &context_bytes, &context_len, &events_bytes,
                          &events_len, &err_msg)) {
        return NULL;
    }

    Py_BEGIN_ALLOW_THREADS
    ok = DSPlatformUpdate(platform_handle, (char*)notification_bytes,
                          (int)notification_len, isolate_id, (char*)pc_bytes,
                          (int)pc_len, (char*)line_bytes, (int)line_len,
                          (char*)tick_bytes, (int)tick_len,
                          (char*)program_bytes, (int)program_len,
                          (char*)source_bytes, (int)source_len,
                          (char*)context_bytes, (int)context_len,
                          (char*)events_bytes, (int)events_len,
                          (char*)err_msg, &txn_id, &error);
    Py_END_ALLOW_THREADS

    if (!ok) {
        PyErr_SetString(PlatformError, error);
        free(error);
        return NULL;
    }

    return PyLong_FromUnsignedLongLong(txn_id);
}

static PyObject* py_platform_get_var(PyObject* self, PyObject* args) {
    uint64_t platform_handle;
    const char* name;
    const char* var_name;
    char* result = NULL;
    int result_len = 0;
    char* error = NULL;
    int ok;
    PyObject* py_result;

    if (!PyArg_ParseTuple(args, "Kss", &platform_handle, &name, &var_name)) {
        return NULL;
    }

    Py_BEGIN_ALLOW_THREADS
    ok = DSPlatformGetVar(platform_handle, (char*)name, (char*)var_name,
                          &result, &result_len, &error);
    Py_END_ALLOW_THREADS

    if (!ok) {
        PyErr_SetString(PlatformError, error);
        free(error);
        return NULL;
    }

    py_result = PyBytes_FromStringAndSize(result, result_len);
    free(result);
    return py_result;
}

static PyObject* py_platform_get_trace(PyObject* self, PyObject* args) {
    uint64_t platform_handle;
    const char* name;
    char* result = NULL;
    int result_len = 0;
    char* error = NULL;
    int ok;
    PyObject* py_result;

    if (!PyArg_ParseTuple(args, "Ks", &platform_handle, &name)) {
        return NULL;
    }

    Py_BEGIN_ALLOW_THREADS
    ok = DSPlatformGetTrace(platform_handle, (char*)name, &result, &result_len, &error);
    Py_END_ALLOW_THREADS

    if (!ok) {
        PyErr_SetString(PlatformError, error);
        free(error);
        return NULL;
    }

    py_result = PyBytes_FromStringAndSize(result, result_len);
    free(result);
    return py_result;
}

static PyObject* py_listen_recv(PyObject* self, PyObject* args) {
    uint64_t listen_handle;
    char* result = NULL;
    int result_len = 0;
    char* error = NULL;
    int ok;
    PyObject* py_result;

    if (!PyArg_ParseTuple(args, "K", &listen_handle)) {
        return NULL;
    }

    Py_BEGIN_ALLOW_THREADS
    ok = DSListenRecv(listen_handle, &result, &result_len, &error);
    Py_END_ALLOW_THREADS

    if (!ok) {
        if (strcmp(error, "ffi worker: shutdown") == 0) {
            PyErr_SetString(PlatformShutdownError, error);
        } else {
            PyErr_SetString(PlatformError, error);
        }
        free(error);
        return NULL;
    }

    py_result = PyBytes_FromStringAndSize(result, result_len);
    free(result);
    return py_result;
}

static PyObject* py_listen_write(PyObject* self, PyObject* args) {
    uint64_t write_id;
    int status;
    const char* data_bytes;
    Py_ssize_t data_len;
    char* error = NULL;
    int ok;

    if (!PyArg_ParseTuple(args, "Kiy#", &write_id, &status,
                          &data_bytes, &data_len)) {
        return NULL;
    }

    Py_BEGIN_ALLOW_THREADS
    ok = DSListenWrite(write_id, status, (char*)data_bytes, (int)data_len, &error);
    Py_END_ALLOW_THREADS

    if (!ok) {
        PyErr_SetString(PlatformError, error);
        free(error);
        return NULL;
    }

    Py_RETURN_NONE;
}

static PyObject* py_listen_ack(PyObject* self, PyObject* args) {
    uint64_t ack_id;
    PyObject* txn_id_obj;
    const char* err_msg;
    char* error = NULL;
    int ok;

    if (!PyArg_ParseTuple(args, "KOs", &ack_id, &txn_id_obj, &err_msg)) {
        return NULL;
    }

    uint64_t txn_id;
    uint64_t* txn_id_ptr = NULL;
    if (txn_id_obj != Py_None) {
        txn_id = PyLong_AsUnsignedLongLong(txn_id_obj);
        if (PyErr_Occurred()) return NULL;
        txn_id_ptr = &txn_id;
    }

    Py_BEGIN_ALLOW_THREADS
    ok = DSListenAck(ack_id, txn_id_ptr, (char*)err_msg, &error);
    Py_END_ALLOW_THREADS

    if (!ok) {
        PyErr_SetString(PlatformError, error);
        free(error);
        return NULL;
    }

    Py_RETURN_NONE;
}

static PyObject* py_close_handle(PyObject* self, PyObject* args) {
    uint64_t handle;

    if (!PyArg_ParseTuple(args, "K", &handle)) {
        return NULL;
    }

    DSCloseHandle(handle);

    Py_RETURN_NONE;
}

static PyObject* py_platform_max_stack_depth(PyObject* self, PyObject* args) {
    uint64_t platform_handle;
    int depth;
    char* error = NULL;
    int ok;

    if (!PyArg_ParseTuple(args, "K", &platform_handle)) {
        return NULL;
    }

    Py_BEGIN_ALLOW_THREADS
    ok = DSPlatformMaxStackDepth(platform_handle, &depth, &error);
    Py_END_ALLOW_THREADS

    if (!ok) {
        PyErr_SetString(PlatformError, error);
        free(error);
        return NULL;
    }

    return PyLong_FromLong(depth);
}

static PyMethodDef LibdpslMethods[] = {
    {"transpile", py_transpile, METH_VARARGS, NULL},
    {"new_postgres", py_new_postgres, METH_VARARGS, NULL},
    {"spawn_inspector", py_spawn_inspector, METH_VARARGS, NULL},
    {"platform_listen", py_platform_listen, METH_VARARGS, NULL},
    {"platform_allocate", py_platform_allocate, METH_VARARGS, NULL},
    {"platform_spawn", py_platform_spawn, METH_VARARGS, NULL},
    {"platform_update", py_platform_update, METH_VARARGS, NULL},
    {"platform_get_var", py_platform_get_var, METH_VARARGS, NULL},
    {"platform_get_trace", py_platform_get_trace, METH_VARARGS, NULL},
    {"listen_recv", py_listen_recv, METH_VARARGS, NULL},
    {"listen_ack", py_listen_ack, METH_VARARGS, NULL},
    {"listen_write", py_listen_write, METH_VARARGS, NULL},
    {"close_handle", py_close_handle, METH_VARARGS, NULL},
    {"platform_max_stack_depth", py_platform_max_stack_depth, METH_VARARGS, NULL},
    {NULL, NULL, 0, NULL}
};

static struct PyModuleDef libdpslmodule = {
    PyModuleDef_HEAD_INIT,
    "libdpsl",
    NULL,
    -1,
    LibdpslMethods
};

PyMODINIT_FUNC PyInit_libdpsl(void) {
    PyObject* m = PyModule_Create(&libdpslmodule);
    if (m == NULL) {
        return NULL;
    }

    PlatformError = PyErr_NewException("libdpsl.PlatformError", NULL, NULL);
    Py_XINCREF(PlatformError);
    if (PyModule_AddObject(m, "PlatformError", PlatformError) < 0) {
        Py_XDECREF(PlatformError);
        Py_CLEAR(PlatformError);
        Py_DECREF(m);
        return NULL;
    }

    PlatformShutdownError = PyErr_NewException("libdpsl.PlatformShutdownError", PlatformError, NULL);
    Py_XINCREF(PlatformShutdownError);
    if (PyModule_AddObject(m, "PlatformShutdownError", PlatformShutdownError) < 0) {
        Py_XDECREF(PlatformShutdownError);
        Py_CLEAR(PlatformShutdownError);
        Py_DECREF(m);
        return NULL;
    }

    return m;
}
