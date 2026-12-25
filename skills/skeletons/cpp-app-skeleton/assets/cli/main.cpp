#include <iostream>
#include <string_view>

int main(int argc, char **argv) {
    if (argc != 2 || std::string_view(argv[1]).empty()) {
        std::cerr << "Usage: tool <text>\n";
        return 2;
    }
    std::cout << argv[1] << '\n' << std::flush;
    return std::cout ? 0 : 1;
}
