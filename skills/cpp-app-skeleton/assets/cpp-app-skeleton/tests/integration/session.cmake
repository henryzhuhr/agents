execute_process(COMMAND "${SERVER}"
    INPUT_FILE "${CMAKE_CURRENT_LIST_DIR}/session.txt"
    OUTPUT_VARIABLE output RESULT_VARIABLE status TIMEOUT 5)
if(NOT status STREQUAL "0" OR NOT output STREQUAL "NOT FOUND\nOK\n42\nERROR\nERROR\nERROR\n42\n")
    message(FATAL_ERROR "server exited with ${status}, received [${output}]")
endif()
