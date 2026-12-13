execute_process(COMMAND "${WORKER}" --once
    RESULT_VARIABLE status OUTPUT_VARIABLE output TIMEOUT 5)
if(NOT status STREQUAL "0" OR NOT output STREQUAL "tick 1\n")
    message(FATAL_ERROR "worker --once returned ${status}, output [${output}]")
endif()

execute_process(COMMAND "${WORKER}" --invalid
    RESULT_VARIABLE status ERROR_VARIABLE error TIMEOUT 5)
if(NOT status STREQUAL "2" OR NOT error MATCHES "Usage: worker")
    message(FATAL_ERROR "invalid argument returned ${status}, stderr [${error}]")
endif()
