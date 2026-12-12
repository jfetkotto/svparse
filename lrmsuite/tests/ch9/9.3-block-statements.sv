// lrm: 9.3
// expect: pass
module m;
  int a, b;
  initial begin : seq
    a = 1;
    b = 2;
  end
  initial fork : par
    a = 3;
    b = 4;
  join
endmodule
