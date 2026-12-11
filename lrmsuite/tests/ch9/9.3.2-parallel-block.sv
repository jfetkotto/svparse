// lrm: 9.3.2
// expect: pass
module m;
  int x, y;
  initial begin
    fork
      x = 1;
      y = 2;
    join
    fork #1 x = 3; #2 y = 4; join_any
    fork #1 x = 5; join_none
    fork : f
      #1 x = 6;
    join : f
  end
endmodule
