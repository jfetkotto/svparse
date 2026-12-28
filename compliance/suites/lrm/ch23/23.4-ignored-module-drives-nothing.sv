// lrm: 23.4 6.5
// expect: pass
// Nothing instantiates inner, which has ports: it is ignored, and k has one driver.
module top (output logic k);
  module inner (input logic a);
    assign k = a;
  endmodule
  assign k = 0;
endmodule
