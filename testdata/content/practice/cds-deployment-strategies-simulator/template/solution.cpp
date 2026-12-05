#include <bits/stdc++.h>
using namespace std;

int main() {
    string line;
    vector<string> lines;
    while (getline(cin, line)) {
        if (!line.empty()) lines.push_back(line);
    }
    // Track (current index, passed flag) and process events in order; break on rollback.
    // TODO: implement the solution and print the result
    return 0;
}
