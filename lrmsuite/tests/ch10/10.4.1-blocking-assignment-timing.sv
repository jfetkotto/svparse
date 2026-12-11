// lrm: 10.4.1 9.4.5
// expect: pass
module m;
  logic a, b;
  initial begin
    #1 a = 1;
    a = #2 b;
  end
endmodule
