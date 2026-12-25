cmake_minimum_required(VERSION 3.20)
if(CMAKE_SOURCE_DIR STREQUAL CMAKE_CURRENT_SOURCE_DIR)
    project(worker LANGUAGES CXX)
    include(CTest)
endif()

find_package(Threads REQUIRED)
add_executable(worker main.cpp)
target_compile_features(worker PRIVATE cxx_std_20)
target_link_libraries(worker PRIVATE Threads::Threads)
set_target_properties(worker PROPERTIES CXX_EXTENSIONS OFF)

if(BUILD_TESTING AND NOT CMAKE_CROSSCOMPILING)
    add_test(NAME worker_arguments COMMAND ${CMAKE_COMMAND}
        "-DWORKER=$<TARGET_FILE:worker>"
        -P "${CMAKE_CURRENT_SOURCE_DIR}/tests/worker.cmake")
    if(UNIX)
        find_package(Python3 3.7 QUIET COMPONENTS Interpreter)
        if(Python3_Interpreter_FOUND)
            add_test(NAME worker_shutdown COMMAND Python3::Interpreter
                "${CMAKE_CURRENT_SOURCE_DIR}/tests/worker_shutdown.py"
                "$<TARGET_FILE:worker>")
            set_tests_properties(worker_shutdown PROPERTIES TIMEOUT 15)
        endif()
    endif()
endif()
