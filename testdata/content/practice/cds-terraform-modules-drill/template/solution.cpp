#include <bits/stdc++.h>
using namespace std;

int main() {
    string line;
    vector<string> lines;
    while (getline(cin, line)) {
        if (!line.empty()) lines.push_back(line);
    }
    // Build a dependency graph from inputs whose source module really exports the output, then run a heap-based topological sort.
    // TODO: implement the solution and print the result
    return 0;
}
