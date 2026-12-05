#include <iostream>
#include <sstream>
#include <string>
#include <vector>

int main() {
    std::ios::sync_with_stdio(false);
    std::cin.tie(nullptr);
    std::ostringstream buf;
    buf << std::cin.rdbuf();
    std::istringstream in(buf.str());
    std::string line;
    std::vector<std::string> lines;
    while (std::getline(in, line)) lines.push_back(line);
    // TODO: implement the solution using `lines`
    return 0;
}
