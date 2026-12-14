// lrm: A.6.6
// expect: pass
// if-else chains with unique, unique0 or priority qualifiers.
module m;
  int a, b;
  initial begin
    if (a) b = 1; else if (b) a = 1; else a = 0;
    unique if (a) b = 1;
    priority if (a) b = 1;
    unique0 if (a) b = 1;
  end
endmodule
