cmake_minimum_required(VERSION 3.22)
project(sonora_qwen LANGUAGES C CXX)
set(CMAKE_CXX_STANDARD 17)
set(CMAKE_POSITION_INDEPENDENT_CODE ON)
# CPU-only baseline builds must be portable across devices.
foreach(option BUILD_SHARED_LIBS GGML_NATIVE GGML_OPENMP GGML_BLAS GGML_ACCELERATE
               GGML_METAL GGML_AVX GGML_AVX2 GGML_FMA GGML_F16C GGML_BMI2 QWEN3_TTS_COREML)
    set(${option} OFF CACHE BOOL "" FORCE)
endforeach()
add_subdirectory("${QWEN_SRC}" qwen EXCLUDE_FROM_ALL)
if(IOS)
    # Package the entire dependency graph for static linking by cgo.
    add_custom_target(sonora_qwen
        COMMAND xcrun --sdk iphoneos libtool -static -o "${OUTPUT_DIR}/libsonora_qwen.a"
            $<TARGET_FILE:qwen3_tts> $<TARGET_FILE:text_tokenizer>
            $<TARGET_FILE:tts_transformer> $<TARGET_FILE:audio_tokenizer_encoder>
            $<TARGET_FILE:speech_tokenizer_encoder> $<TARGET_FILE:audio_tokenizer_decoder>
            $<TARGET_FILE:ggml> $<TARGET_FILE:ggml-cpu> $<TARGET_FILE:ggml-base>
        DEPENDS qwen3_tts VERBATIM)
else()
    add_library(sonora_qwen SHARED "${QWEN_SRC}/src/qwen3_tts_c.cpp")
    target_link_libraries(sonora_qwen PRIVATE qwen3_tts)
    set_target_properties(sonora_qwen PROPERTIES LIBRARY_OUTPUT_DIRECTORY "${OUTPUT_DIR}")
    if(ANDROID)
        target_link_libraries(sonora_qwen PRIVATE log)
        target_link_options(sonora_qwen PRIVATE "-Wl,-z,max-page-size=16384" "-Wl,--strip-debug")
    endif()
endif()
