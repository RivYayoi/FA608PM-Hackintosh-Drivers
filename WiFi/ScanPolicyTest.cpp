// SPDX-License-Identifier: GPL-2.0
#include "TX6ScanPolicy.hpp"
#include <cassert>
#include <cstdio>

int main() {
    using Policy = TX6ScanPolicy;
    constexpr uint64_t sec = 1000000000ULL;
    unsigned checked = 0;
    for (unsigned fps = 0; fps <= 100; ++fps) {
        for (unsigned age = 1; age <= 301; ++age) {
            Policy policy;
            policy.join(sec, 100);
            auto expected = age < 30 ? Policy::Cooldown :
                (fps >= 50 && age < 300) ? Policy::HeavyTraffic :
                (fps >= 8 && age < 90) ? Policy::ModerateTraffic : Policy::Allow;
            assert(policy.evaluate((age+1)*sec, 100+fps*age, 0) == expected);
            ++checked;
        }
    }
    Policy policy;
    policy.join(sec, 0);
    assert(policy.evaluate(91*sec, 4500, 0) == Policy::HeavyTraffic);
    assert(policy.evaluate(91*sec+1, 4500, 0) == Policy::HeavyTraffic);
    assert(!tx6_scan_broad(false, 0, 2));
    assert(!tx6_scan_broad(true, 1, 2));
    assert(!tx6_scan_broad(true, 0, 1));
    assert(tx6_scan_broad(true, 0, 2));
    assert(tx6_scan_window(0, false, false) == 0);
    assert(tx6_scan_window(1, false, false) == 1);
    assert(tx6_scan_window(3, false, false) == 2);
    assert(tx6_scan_window(3, true, false) == 1);
    assert(tx6_scan_window(3, false, true) == 1);
    assert(tx6_scan_next(37, 2, 39) == 0);
    assert(tx6_scan_next(36, 2, 39) == 38);
    std::printf("PASS %u traffic/time cases + pacing, directed and window checks\n", checked);
}
