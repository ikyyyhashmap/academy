#include <bits/stdc++.h>
using namespace std;

int main() {
    string line;
    vector<string> lines;
    while (getline(cin, line)) {
        if (!line.empty()) lines.push_back(line);
    }
    // Group exceptions in a dict keyed by (policy, ns/name), then loop policies sorted, filtering resources by kind and fnmatch of namespace.
    // TODO: implement the solution and print the result
    return 0;
}
