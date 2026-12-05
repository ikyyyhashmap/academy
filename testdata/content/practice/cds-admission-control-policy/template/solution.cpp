#include <bits/stdc++.h>
using namespace std;

int main() {
    string line;
    vector<string> lines;
    while (getline(cin, line)) {
        if (!line.empty()) lines.push_back(line);
    }
    // Compile each policy into (kind, image globs, rule pairs); per request, filter policies by kind, then fnmatch image, then any attribute equal to a rule pair.
    // TODO: implement the solution and print the result
    return 0;
}
