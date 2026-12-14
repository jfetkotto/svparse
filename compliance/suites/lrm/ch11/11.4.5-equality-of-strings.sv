// lrm: 11.4.5 6.16
// expect: pass
module m;
  string a, b;
  bit r;
  initial begin
    r = a == b;
    r = a != "x";
    r = a === b;
    r = a < b;
  end
endmodule
