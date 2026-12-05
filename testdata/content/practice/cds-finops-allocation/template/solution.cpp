#include <bits/stdc++.h>
using namespace std;

int main() {
    string line;
    vector<string> lines;
    while (getline(cin, line)) {
        if (!line.empty()) lines.push_back(line);
    }
    // Aggregate billing lines into a dict keyed by (team, service) in one pass, then iterate teams in budget order.
    // TODO: implement the solution and print the result
    return 0;
}
