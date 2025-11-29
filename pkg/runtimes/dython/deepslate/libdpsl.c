#define PY_SSIZE_T_CLEAN
#include <Python.h>
#include <stdlib.h>

static PyObject* PlatformError;
static PyObject* PlatformShutdownError;

extern int DSTranspilePython(char* source, char** result, char** error);
extern int DSNewPostgres(
    unsigned long id,
    char* dburl,
    char* addr,
    unsigned long interval,
    unsigned long timer_res,
    unsigned long limit,
    unsigned long long* handle,
    char** error
);
extern int DSSpawnInspector(
    unsigned long long platform_handle,
    char* addr,
    unsigned long long* cancel_handle,
    char** error
);
extern int DSPlatformListen(
    unsigned long long platform_handle,
    unsigned long parallelism,
    unsigned long long* listen_handle,
    char** error
);
extern int DSPlatformAllocate(
    unsigned long long platform_handle,
    unsigned long long* alloc_id,
    char** error
);
extern int DSPlatformCreate(
    unsigned long long platform_handle,
    int pc,
    int line,
    int tick,
    char* events_bytes,
    int events_len,
    char* err_msg,
    char* name,
    char* program,
    char* source,
    char* lang,
    unsigned long long alloc_id,
    char* context_bytes,
    int context_len,
    unsigned long long* id,
    int* exists,
    char** error
);
extern int DSPlatformUpdate(
    unsigned long long platform_handle,
    char* notification_bytes,
    int notification_len,
    unsigned long long isolate_id,
    int curr_tick,
    int pc,
    int line,
    int next_tick,
    char* events_bytes,
    int events_len,
    char* err_msg,
    char* source,
    char* context_bytes,
    int context_len,
    char** error
);
extern int DSPlatformGetVar(
    unsigned long long platform_handle,
    char* name,
    char* var_name,
    char** result,
    int* result_len,
    char** error
);
extern int DSPlatformGetTrace(
    unsigned long long platform_handle,
    char* name,
    char** result,
    int* result_len,
    char** error
);
extern int DSListenRecv(
    unsigned long long listen_handle,
    char** result,
    int* result_len,
    char** error
);
extern int DSListenAck(
    unsigned long long ack_id,
    char* err_msg,
    char** error
);
extern void DSCloseHandle(unsigned long long handle);

static PyObject* py_transpile(PyObject* self, PyObject* args) {
    const char* source;
    char* result = NULL;
    char* error = NULL;
    int ok;
    PyObject* py_result;

    if (!PyArg_ParseTuple(args, "s", &source)) {
        return NULL;
    }

    Py_BEGIN_ALLOW_THREADS
    ok = DSTranspilePython((char*)source, &result, &error);
    Py_END_ALLOW_THREADS

    if (!ok) {
        PyErr_SetString(PlatformError, error);
        free(error);
        return NULL;
    }

    py_result = PyUnicode_FromString(result);
    free(result);
    return py_result;
}

static PyObject* py_new_postgres(PyObject* self, PyObject* args) {
    unsigned long id;
    const char* dburl;
    const char* addr;
    unsigned long interval;
    unsigned long timer_res;
    unsigned long limit;
    unsigned long long handle;
    char* error = NULL;
    int ok;

    if (!PyArg_ParseTuple(args, "ksskkk", &id, &dburl, &addr, &interval,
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
    unsigned long long platform_handle;
    const char* addr;
    unsigned long long cancel_handle;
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

static PyObject* py_platform_listen(PyObject* self, PyObject* args) {
    unsigned long long platform_handle;
    unsigned long parallelism;
    unsigned long long listen_handle;
    char* error = NULL;
    int ok;

    if (!PyArg_ParseTuple(args, "Kk", &platform_handle, &parallelism)) {
        return NULL;
    }

    Py_BEGIN_ALLOW_THREADS
    ok = DSPlatformListen(platform_handle, parallelism, &listen_handle, &error);
    Py_END_ALLOW_THREADS

    if (!ok) {
        PyErr_SetString(PlatformError, error);
        free(error);
        return NULL;
    }

    return PyLong_FromUnsignedLongLong(listen_handle);
}

static PyObject* py_platform_allocate(PyObject* self, PyObject* args) {
    unsigned long long platform_handle;
    unsigned long long alloc_id;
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

static PyObject* py_platform_create(PyObject* self, PyObject* args) {
    unsigned long long platform_handle;
    int pc;
    int line;
    int tick;
    const char* events_bytes;
    Py_ssize_t events_len;
    const char* err_msg;
    const char* name;
    const char* program;
    const char* source;
    const char* lang;
    unsigned long long alloc_id;
    const char* context_bytes;
    Py_ssize_t context_len;
    unsigned long long id;
    int exists;
    char* error = NULL;
    int ok;

    if (!PyArg_ParseTuple(args, "Kiiiy#sssssKy#", &platform_handle, &pc, &line,
                          &tick, &events_bytes, &events_len, &err_msg, &name,
                          &program, &source, &lang, &alloc_id, &context_bytes,
                          &context_len)) {
        return NULL;
    }

    Py_BEGIN_ALLOW_THREADS
    ok = DSPlatformCreate(platform_handle, pc, line, tick, (char*)events_bytes,
                          (int)events_len, (char*)err_msg, (char*)name,
                          (char*)program, (char*)source, (char*)lang, alloc_id,
                          (char*)context_bytes, (int)context_len,
                          &id, &exists, &error);
    Py_END_ALLOW_THREADS

    if (!ok) {
        PyErr_SetString(PlatformError, error);
        free(error);
        return NULL;
    }

    return Py_BuildValue("(Ki)", id, exists);
}

static PyObject* py_platform_update(PyObject* self, PyObject* args) {
    unsigned long long platform_handle;
    const char* notification_bytes;
    Py_ssize_t notification_len;
    unsigned long long isolate_id;
    int curr_tick;
    int pc;
    int line;
    int next_tick;
    const char* events_bytes;
    Py_ssize_t events_len;
    const char* err_msg;
    const char* source;
    const char* context_bytes;
    Py_ssize_t context_len;
    char* error = NULL;
    int ok;

    if (!PyArg_ParseTuple(args, "Ky#Kiiiiy#ssy#", &platform_handle,
                          &notification_bytes, &notification_len,
                          &isolate_id, &curr_tick, &pc, &line, &next_tick,
                          &events_bytes, &events_len, &err_msg, &source,
                          &context_bytes, &context_len)) {
        return NULL;
    }

    Py_BEGIN_ALLOW_THREADS
    ok = DSPlatformUpdate(platform_handle, (char*)notification_bytes,
                          (int)notification_len, isolate_id, curr_tick, pc,
                          line, next_tick, (char*)events_bytes, (int)events_len,
                          (char*)err_msg, (char*)source, (char*)context_bytes,
                          (int)context_len, &error);
    Py_END_ALLOW_THREADS

    if (!ok) {
        PyErr_SetString(PlatformError, error);
        free(error);
        return NULL;
    }

    Py_RETURN_NONE;
}

static PyObject* py_platform_get_var(PyObject* self, PyObject* args) {
    unsigned long long platform_handle;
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
    unsigned long long platform_handle;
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
    unsigned long long listen_handle;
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
        if (strcmp(error, "python worker: shutdown") == 0) {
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

static PyObject* py_listen_ack(PyObject* self, PyObject* args) {
    unsigned long long ack_id;
    const char* err_msg;
    char* error = NULL;
    int ok;

    if (!PyArg_ParseTuple(args, "Ks", &ack_id, &err_msg)) {
        return NULL;
    }

    Py_BEGIN_ALLOW_THREADS
    ok = DSListenAck(ack_id, (char*)err_msg, &error);
    Py_END_ALLOW_THREADS

    if (!ok) {
        PyErr_SetString(PlatformError, error);
        free(error);
        return NULL;
    }

    Py_RETURN_NONE;
}

static PyObject* py_close_handle(PyObject* self, PyObject* args) {
    unsigned long long handle;

    if (!PyArg_ParseTuple(args, "K", &handle)) {
        return NULL;
    }

    DSCloseHandle(handle);

    Py_RETURN_NONE;
}

static PyMethodDef LibdpslMethods[] = {
    {"transpile", py_transpile, METH_VARARGS, NULL},
    {"new_postgres", py_new_postgres, METH_VARARGS, NULL},
    {"spawn_inspector", py_spawn_inspector, METH_VARARGS, NULL},
    {"platform_listen", py_platform_listen, METH_VARARGS, NULL},
    {"platform_allocate", py_platform_allocate, METH_VARARGS, NULL},
    {"platform_create", py_platform_create, METH_VARARGS, NULL},
    {"platform_update", py_platform_update, METH_VARARGS, NULL},
    {"platform_get_var", py_platform_get_var, METH_VARARGS, NULL},
    {"platform_get_trace", py_platform_get_trace, METH_VARARGS, NULL},
    {"listen_recv", py_listen_recv, METH_VARARGS, NULL},
    {"listen_ack", py_listen_ack, METH_VARARGS, NULL},
    {"close_handle", py_close_handle, METH_VARARGS, NULL},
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
