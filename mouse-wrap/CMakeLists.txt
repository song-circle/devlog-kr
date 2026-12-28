cmake_minimum_required(VERSION 3.21)
project(mouse_wrap VERSION 0.1.0 LANGUAGES C RC)

# CRT를 정적으로 넣어 exe 하나만으로 실행되게 한다
set(CMAKE_MSVC_RUNTIME_LIBRARY "MultiThreaded$<$<CONFIG:Debug>:Debug>")
add_compile_definitions(UNICODE _UNICODE)
add_compile_options($<$<COMPILE_LANGUAGE:C>:/W4> $<$<COMPILE_LANGUAGE:C>:/utf-8>)

add_executable(mouse-wrap WIN32 main.c wrap.c app.rc)
target_link_libraries(mouse-wrap PRIVATE user32 shell32 advapi32)

enable_testing()
add_executable(wrap-test wrap_test.c wrap.c)
add_test(NAME wrap COMMAND wrap-test)
