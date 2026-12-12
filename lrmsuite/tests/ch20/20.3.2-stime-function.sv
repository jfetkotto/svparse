// lrm: 20.3.2
// expect: pass
module m;
  logic [31:0] t;
  initial begin
    #5 t = $stime;
  end
endmodule
