#pragma once

#include "myproject/export.hpp"

#include <optional>
#include <string>
#include <unordered_map>

namespace myproject {
class myproject_API Storage {
  public:
    void set(std::string key, std::string value);
    std::optional<std::string> get(const std::string &key) const;

  private:
    std::unordered_map<std::string, std::string> entries_;
};
} // namespace myproject
