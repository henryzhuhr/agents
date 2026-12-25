cmake_minimum_required(VERSION 3.20)
project(sdk_consumer LANGUAGES CXX)

find_package(myproject 1 CONFIG REQUIRED)
add_executable(consumer main.cpp)
target_link_libraries(consumer PRIVATE myproject::myproject)
enable_testing()
add_test(NAME consume_sdk COMMAND consumer)
