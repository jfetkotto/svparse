// lrm: 7.12.2
// expect: pass
module m;
  int a [] = '{3, 1, 2};
  string s [$];
  initial begin
    a.reverse();
    a.sort();
    a.rsort();
    a.shuffle();
    a.sort with (item % 2);
    s.sort with (item.len());
  end
endmodule
