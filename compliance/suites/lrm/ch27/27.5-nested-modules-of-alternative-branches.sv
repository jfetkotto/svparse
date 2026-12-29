// lrm: 27.5 23.4 6.5
// expect: pass
// One of the two drives k in each instance of outer, and never both.
module outer #(parameter bit P = 0) (output logic k);
  module one;
    assign k = 1;
  endmodule
  module zero;
    assign k = 0;
  endmodule
  if (P) begin : g
    one u ();
  end else begin : g
    zero u ();
  end
endmodule
module top (output logic [1:0] y);
  outer #(0) a (y[0]);
  outer #(1) b (y[1]);
endmodule
