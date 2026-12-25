#include "myproject/server.hpp"
#include "myproject/engine.hpp"
#include "protocol/command.hpp"

#include <istream>
#include <ostream>
#include <string>

namespace myproject {
void serve(std::istream &input, std::ostream &output) {
    Engine engine;
    std::string line;
    while (std::getline(input, line)) {
        Command command;
        if (!command.parse(line)) {
            output << "ERROR\n";
        } else if (command.verb == "SET") {
            engine.set(command.key, command.value);
            output << "OK\n";
        } else {
            output << engine.get(command.key).value_or("NOT FOUND") << '\n';
        }
    }
}
} // namespace myproject
