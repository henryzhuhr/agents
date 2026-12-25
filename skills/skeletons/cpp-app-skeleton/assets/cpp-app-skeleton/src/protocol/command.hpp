#pragma once

#include <sstream>
#include <string>

namespace myproject {
struct Command {
    std::string verb, key, value;

    bool parse(const std::string &line) {
        std::istringstream fields(line);
        if (!(fields >> verb >> key)) {
            return false;
        }
        if (verb == "SET" && !(fields >> value)) {
            return false;
        }
        std::string extra;
        return (verb == "GET" || verb == "SET") && !(fields >> extra);
    }
};
} // namespace myproject
