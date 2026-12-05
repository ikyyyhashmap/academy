#include <bits/stdc++.h>
using namespace std;

struct Quota { long long c, m, p, uc = 0, um = 0, up = 0; };

int main() {
    int q; if (!(cin >> q)) return 0;
    map<string, Quota> quota;
    for (int i = 0; i < q; i++) {
        string t; Quota x; cin >> t >> x.c >> x.m >> x.p; quota[t] = x;
    }
    int s; cin >> s;
    map<string, string> secrets;
    for (int i = 0; i < s; i++) { string n, sc; cin >> n >> sc; secrets[n] = sc; }
    int w; cin >> w;
    for (int i = 0; i < w; i++) {
        string name, tenant, image, secret; long long cpu, mem, reps; int hostnet, priv;
        cin >> name >> tenant >> cpu >> mem >> reps >> image >> secret >> hostnet >> priv;
        vector<string> reasons;
        // TODO policies 1-7 (image-tag, resources, host-network, privileged,
        // secret-missing, secret-scope, tenant-unknown)
        if (!reasons.empty()) {
            cout << name << " DENY";
            for (size_t j = 0; j < reasons.size(); j++) cout << (j ? "," : " ") << reasons[j];
            cout << "\n";
        } else {
            // TODO quota check and totals update
            cout << name << " ALLOW\n";
        }
    }
    for (auto& [t, x] : quota)
        cout << "tenant " << t << " cpu=" << x.uc << "/" << x.c << " mem=" << x.um << "/" << x.m
             << " pods=" << x.up << "/" << x.p << "\n";
    return 0;
}
