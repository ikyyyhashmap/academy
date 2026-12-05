#include <iostream>
#include <sstream>
#include <string>
#include <vector>

int main() {
    std::ostringstream buf;
    buf << std::cin.rdbuf();
    std::vector<std::string> lines;
    std::istringstream in(buf.str());
    std::string line;
    while (std::getline(in, line)) lines.push_back(line);
    // TODO: parse input and implement the solution
    return 0;
}
