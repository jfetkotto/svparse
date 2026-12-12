// lrm: 12.4.2
// expect: pass
module m;
  int a, b;
  initial begin
    unique if (a == 1) b = 1; else if (a == 2) b = 2;
    unique0 if (a == 1) b = 1; else if (a == 2) b = 2; else b = 3;
    priority if (a == 1) b = 1; else if (a == 2) b = 2; else b = 3;
    unique if (a) b = 1;
  end
endmodule
