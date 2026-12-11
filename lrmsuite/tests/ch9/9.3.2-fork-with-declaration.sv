// lrm: 9.3.2
// expect: pass
module m;
  initial fork
    int a = 1;
    begin a = 2; end
  join
endmodule
