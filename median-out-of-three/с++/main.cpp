#include <iostream>
#include <array>
#include <algorithm>

int main()
{
  std::array<int, 3> a;
  for (auto &x : a)
    std::cin >> x;
  std::ranges::sort(a);
  std::cout << a[1] << '\n';
}
