- For all the functions that return a block type from deepslate, those can be called directly
- For others, the function called needs to be wrapped in Await block for checkpoint
- For pure function calls marks with pure(), the need to be wrapped in Sync block
- Language support summary for both Golang and Python
  - All types of import statements (in Go)
  - Error handling is multiple return values for Go and union type for Python
  - Promise.all equivalents
    - sync.WaitGroup for Go
    - asyncio.TaskGroup
  - Promise.any equivalents
    - chan type in Go
    - asyncio.Queue
  - Spawning a task
    - asyncio.create_task
    - THe Go keyword
  - Mutex
    - sync.Mutex type
    - asyncio.Lock object

- asyncio.TaskGroup should also deal with nested tasks
- Function param passing, create task is an event with the serialized variables being part of the event
  - Mutex, channel (queue), waitgroup are all string internally
- Every mutex acquire and release is an Event? There is also a separate Mutex table to store all of the Mutex
- Chen send and chan receive are events, there is a separate table holding an array per (and consumed flag array) per channel?
  Should we unify the events table? Maybe?

Tasks

- [x] We need to unify the events table and have timers and requests poll the same table
  - The new table will have the columns
    id BIGSERIAL PRIMARY KEY,
    key TEXT NOT NULL UNIQUE,
    event JSONB NOT NULL,
    cache JSONB NOT NULL,
    notified BOOLEAN NOT NULL DEFAULT false,
    lock INT NOT NULL DEFAULT -1
  - timers and request go routine to use this new unified table
  - ensure the tests continue to pass

- [x] Next make Python and Go transpilers treat chan (or asyncio.Queue), sync.WaitGroup (or asyncio.TaskGroup), sync.Mutex (or asyncio.Lock) as string. We need to ensure the ast and the parser and the lexer also supports these types and constructs

- [x] We need to add support for the differentiating pure and impure functions
  - An Impure block will be compiled to an Await instruction that yields
  - That await block will return an effect event, which will be stored in the events table
  - The effect go routine will then pick up this event, run the effect cache the response (just like the requests go routine) and send a platform notification

- We need a function to gather import metadata
  - Every symbol being imported, weather they are a function, weather they are a function return the Block type from deepslate

- We need to support function calls also add a test for it
  - We need to know which functions calls return a Block type from deepslate and the ones that don't
  - The ones that return a block type can be called directly in the transpiler output
  - The ones that are surrounded by pure, can be wrapped using the Sync keyword
  - The rest has to be wrapped with Impure blockt
  - Move functions from block.go or blocks.py to stdlib and prelude

- Add a new table for mutexes, channels and wait groups (use a single table called sync?)
- Add new event types for
  - acquiring a mutex
  - releasing a mutex
  - sending to a channel
  - listening to a channel
  - add to wait group
  - wait on a wait group
  - effect

- modify the postgres platform to recognize these event types, and execute them
