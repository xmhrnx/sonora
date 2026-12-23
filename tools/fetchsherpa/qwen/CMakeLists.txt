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
# Qwen vendors an older copy of llama.cpp's Unicode functions. Keep
# the two tokenizers distinct, including in the iOS static archive.
foreach(symbol byte_to_utf8 cpt_flags cpt_flags_from_cpt cpt_flags_from_utf8
               cpt_from_utf8 cpt_is_han cpt_to_utf8 cpts_from_utf8
               cpts_normalize_nfd len_utf8 map_lowercase map_uppercase
               ranges_flags ranges_nfd regex_split set_whitespace tolower utf8_to_byte)
    target_compile_definitions(text_tokenizer PRIVATE "unicode_${symbol}=qwen_unicode_${symbol}")
endforeach()
# Use a single ggml backend for speech and language inference.
set(LLAMA_BUILD_COMMON OFF CACHE BOOL "" FORCE)
set(LLAMA_BUILD_APP OFF CACHE BOOL "" FORCE)
set(LLAMA_ALL_WARNINGS OFF CACHE BOOL "" FORCE)
add_subdirectory("${LLAMA_SRC}" llama EXCLUDE_FROM_ALL)
target_precompile_headers(llama PRIVATE "${LLAMA_SRC}/src/models/models.h")
if(IOS)
    # Package the entire dependency graph for static linking by cgo.
    add_custom_target(sonora_qwen
        COMMAND xcrun --sdk iphoneos libtool -static -o "${OUTPUT_DIR}/libsonora_qwen.a"
            $<TARGET_FILE:llama> $<TARGET_FILE:qwen3_tts> $<TARGET_FILE:text_tokenizer>
            $<TARGET_FILE:tts_transformer> $<TARGET_FILE:audio_tokenizer_encoder>
            $<TARGET_FILE:speech_tokenizer_encoder> $<TARGET_FILE:audio_tokenizer_decoder>
            $<TARGET_FILE:ggml> $<TARGET_FILE:ggml-cpu> $<TARGET_FILE:ggml-base>
        DEPENDS qwen3_tts llama VERBATIM)
else()
    add_library(sonora_qwen SHARED "${QWEN_SRC}/src/qwen3_tts_c.cpp")
    target_link_libraries(sonora_qwen PRIVATE qwen3_tts "-Wl,--whole-archive" llama "-Wl,--no-whole-archive")
    set_target_properties(sonora_qwen PROPERTIES LIBRARY_OUTPUT_DIRECTORY "${OUTPUT_DIR}")
    if(ANDROID)
        target_link_libraries(sonora_qwen PRIVATE log)
        target_link_options(sonora_qwen PRIVATE "-Wl,-z,max-page-size=16384" "-Wl,--strip-debug")
    endif()
endif()
