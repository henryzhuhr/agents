#pragma once

#include "myproject/export.hpp"

#include <memory>
#include <optional>
#include <string>

namespace myproject {
// Each instance owns an independent in-memory store. Serialize access externally.
class myproject_API Engine {
  public:
    Engine();
    ~Engine();
    Engine(const Engine &) = delete;
    Engine &operator=(const Engine &) = delete;

    // Closing discards all data. Subsequent reads and writes throw std::logic_error.
    void close() noexcept;
    bool is_open() const noexcept;
    void set(std::string key, std::string value);
    std::optional<std::string> get(const std::string &key) const;

  private:
    struct Impl;
    std::unique_ptr<Impl> impl_;
    Impl &require_open() const;
};
} // namespace myproject
