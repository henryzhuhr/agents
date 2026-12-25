#pragma once

#include "myproject/export.hpp"

#include <iosfwd>

namespace myproject {
myproject_API void serve(std::istream &input, std::ostream &output);
} // namespace myproject
