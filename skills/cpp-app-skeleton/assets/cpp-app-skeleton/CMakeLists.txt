cmake_minimum_required(VERSION 3.20)
project(myproject VERSION 1.0.0 LANGUAGES CXX)

option(BUILD_SHARED_LIBS "Build shared libraries" OFF)
option(BUILD_CLI "Build the interactive CLI" ON)
option(BUILD_WORKER "Build the periodic worker" OFF)

option(BUILD_EXAMPLES "Build the embedded engine example" OFF)
option(BUILD_BENCHMARKS "Build engine microbenchmarks" OFF)

set(CMAKE_CXX_EXTENSIONS OFF)
include(GNUInstallDirs)
include(GenerateExportHeader)
add_library(myproject
    src/core/engine.cpp
    src/storage/storage.cpp
)
add_library(myproject::myproject ALIAS myproject)
target_compile_features(myproject PUBLIC cxx_std_20)
set_target_properties(myproject PROPERTIES
    VERSION ${PROJECT_VERSION} SOVERSION ${PROJECT_VERSION_MAJOR}
    CXX_VISIBILITY_PRESET hidden VISIBILITY_INLINES_HIDDEN YES)
generate_export_header(myproject
    EXPORT_FILE_NAME generated/myproject/export.hpp
    EXPORT_MACRO_NAME myproject_API
    STATIC_DEFINE myproject_STATIC)
if(NOT BUILD_SHARED_LIBS)
    target_compile_definitions(myproject PUBLIC myproject_STATIC)
endif()
target_include_directories(myproject PUBLIC
    "$<BUILD_INTERFACE:${CMAKE_CURRENT_SOURCE_DIR}/include>"
    "$<BUILD_INTERFACE:${CMAKE_CURRENT_BINARY_DIR}/generated>"
    "$<INSTALL_INTERFACE:${CMAKE_INSTALL_INCLUDEDIR}>"
    PRIVATE src)
include(cmake/install.cmake)

if(BUILD_CLI)
    target_sources(myproject PRIVATE src/server/server.cpp)
    add_executable(server apps/server/main.cpp)
    target_link_libraries(server PRIVATE myproject)
endif()
if(BUILD_WORKER)
    find_package(Threads REQUIRED)
    add_executable(worker apps/worker/main.cpp)
    target_link_libraries(worker PRIVATE myproject Threads::Threads)
endif()

if(BUILD_EXAMPLES)
    add_executable(embed examples/embed.cpp)
    target_link_libraries(embed PRIVATE myproject)
endif()
if(BUILD_BENCHMARKS)
    add_executable(lookup_benchmark benchmarks/lookup.cpp)
    target_link_libraries(lookup_benchmark PRIVATE myproject)
endif()

include(CTest)
if(BUILD_TESTING)
    add_executable(engine_test tests/unit/engine_test.cpp)
    target_link_libraries(engine_test PRIVATE myproject)
    add_executable(storage_test tests/unit/storage_test.cpp)
    target_link_libraries(storage_test PRIVATE myproject)
    if(CMAKE_CROSSCOMPILING AND NOT CMAKE_CROSSCOMPILING_EMULATOR)
        message(STATUS "Cross build: tests compiled only. Run on the target or configure an emulator.")
        return()
    endif()
    add_test(NAME engine_lifecycle COMMAND engine_test)
    add_test(NAME storage COMMAND storage_test)
    # Integration scripts launch binaries directly and require native process semantics.
    if(CMAKE_CROSSCOMPILING)
        return()
    endif()
    if(BUILD_CLI)
        add_test(NAME server_session COMMAND ${CMAKE_COMMAND}
            "-DSERVER=$<TARGET_FILE:server>"
            -P ${CMAKE_CURRENT_SOURCE_DIR}/tests/integration/session.cmake)
    endif()
    if(BUILD_WORKER)
        add_test(NAME worker_arguments COMMAND ${CMAKE_COMMAND}
            "-DWORKER=$<TARGET_FILE:worker>"
            -P ${CMAKE_CURRENT_SOURCE_DIR}/tests/integration/worker.cmake)
        if(UNIX)
            find_package(Python3 3.7 QUIET COMPONENTS Interpreter)
            if(Python3_Interpreter_FOUND)
                add_test(NAME worker_shutdown COMMAND Python3::Interpreter
                    "${CMAKE_CURRENT_SOURCE_DIR}/tests/integration/worker_shutdown.py"
                    "$<TARGET_FILE:worker>")
                set_tests_properties(worker_shutdown PROPERTIES TIMEOUT 15)
            endif()
        endif()
    endif()
endif()
