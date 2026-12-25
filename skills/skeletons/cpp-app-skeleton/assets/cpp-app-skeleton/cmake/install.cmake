include(CMakePackageConfigHelpers)
set(package_dir "${CMAKE_INSTALL_LIBDIR}/cmake/myproject")

install(TARGETS myproject EXPORT myprojectTargets
    ARCHIVE DESTINATION ${CMAKE_INSTALL_LIBDIR}
    LIBRARY DESTINATION ${CMAKE_INSTALL_LIBDIR}
    RUNTIME DESTINATION ${CMAKE_INSTALL_BINDIR})
install(DIRECTORY include/ DESTINATION ${CMAKE_INSTALL_INCLUDEDIR}
    PATTERN "server.hpp" EXCLUDE)
if(BUILD_CLI)
    install(FILES include/myproject/server.hpp DESTINATION ${CMAKE_INSTALL_INCLUDEDIR}/myproject)
endif()
install(FILES "${CMAKE_CURRENT_BINARY_DIR}/generated/myproject/export.hpp"
    DESTINATION ${CMAKE_INSTALL_INCLUDEDIR}/myproject)
install(FILES LICENSE DESTINATION ${CMAKE_INSTALL_DATADIR}/myproject)
install(EXPORT myprojectTargets NAMESPACE myproject::
    FILE myprojectConfig.cmake DESTINATION ${package_dir})
write_basic_package_version_file(
    "${CMAKE_CURRENT_BINARY_DIR}/myprojectConfigVersion.cmake"
    VERSION ${PROJECT_VERSION} COMPATIBILITY SameMajorVersion)
install(FILES "${CMAKE_CURRENT_BINARY_DIR}/myprojectConfigVersion.cmake"
    DESTINATION ${package_dir})
