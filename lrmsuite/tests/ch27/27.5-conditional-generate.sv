// lrm: 27.5
// expect: pass
module m #(parameter int MODE = 1);
  if (MODE == 0) begin : a
    localparam int V = 0;
  end else if (MODE == 1) begin : b
    localparam int V = 1;
  end else begin : c
    localparam int V = 2;
  end
  case (MODE)
    0: wire w0;
    1: wire w1;
    default: wire wd;
  endcase
endmodule
