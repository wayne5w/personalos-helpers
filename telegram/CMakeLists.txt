cmake_minimum_required(VERSION 3.16)
project(pos-telegram CXX)
set(CMAKE_CXX_STANDARD 17)
# TDLib built from its pinned source and installed to a prefix (CMAKE_PREFIX_PATH), static.
find_package(Td REQUIRED)
add_executable(pos-telegram main.cpp)
target_link_libraries(pos-telegram PRIVATE Td::TdJsonStatic)
