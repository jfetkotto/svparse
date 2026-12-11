// lrm: 12.5 12.5.1
// expect: pass
module m;
  logic [1:0] s;
  int r;
  initial begin
    casex (s) 2'b1x: r = 1; 2'bz0: r = 2; default: r = 3; endcase
    casez (s) 2'b1?: r = 1; 2'bz0: r = 2; default: r = 3; endcase
    case (s) 2'b1x: r = 1; default: r = 3; endcase
  end
endmodule
