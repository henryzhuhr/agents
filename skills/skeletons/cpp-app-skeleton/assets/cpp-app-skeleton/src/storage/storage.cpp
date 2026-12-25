#include "myproject/storage.hpp"

#include <utility>

namespace myproject {
void Storage::set(std::string key, std::string value) {
    entries_.insert_or_assign(std::move(key), std::move(value));
}

std::optional<std::string> Storage::get(const std::string &key) const {
    auto it = entries_.find(key);
    if (it == entries_.end()) {
        return std::nullopt;
    }
    return it->second;
}
} // namespace myproject
