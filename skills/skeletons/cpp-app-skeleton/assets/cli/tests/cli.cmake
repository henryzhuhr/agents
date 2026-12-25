execute_process(COMMAND "${TOOL}" "hello world"
    RESULT_VARIABLE status OUTPUT_VARIABLE output ERROR_VARIABLE error TIMEOUT 5)
if(NOT status STREQUAL "0" OR NOT output STREQUAL "hello world\n" OR NOT error STREQUAL "")
    message(FATAL_ERROR "unexpected output: ${status} [${output}] [${error}]")
endif()

execute_process(COMMAND "${TOOL}"
    RESULT_VARIABLE status OUTPUT_VARIABLE output ERROR_VARIABLE error TIMEOUT 5)
if(NOT status STREQUAL "2" OR NOT output STREQUAL "" OR NOT error MATCHES "Usage:")
    message(FATAL_ERROR "unexpected usage: ${status} [${output}] [${error}]")
endif()
