cmake_minimum_required(VERSION 3.20)
project(tool LANGUAGES CXX)

add_executable(tool main.cpp)
target_compile_features(tool PRIVATE cxx_std_20)
set_target_properties(tool PROPERTIES CXX_EXTENSIONS OFF)

include(CTest)
if(BUILD_TESTING AND NOT CMAKE_CROSSCOMPILING)
    add_test(NAME cli_arguments COMMAND ${CMAKE_COMMAND}
        "-DTOOL=$<TARGET_FILE:tool>"
        -P "${CMAKE_CURRENT_SOURCE_DIR}/tests/cli.cmake")
endif()
