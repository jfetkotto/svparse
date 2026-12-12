// lrm: 11.11
// expect: pass
module m;
  logic a;
  wire w;
  assign #(1:2:3) w = a;
  assign #(1:2:3, 4:5:6) w = a;
  initial begin
    #(1:2:3) a = 1;
    #(1:2:3) ;
  end
endmodule
