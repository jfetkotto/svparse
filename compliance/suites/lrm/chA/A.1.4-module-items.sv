// lrm: A.1.4
// expect: pass
// Module items include parameters, nets, continuous assignments, processes,
// generate regions, specify blocks and attributes on any of them.
module m (input logic a, output logic b);
  parameter int Q = 2;
  (* attr *) wire w;
  logic b2;
  assign b = a;
  initial ;
  always_comb b2 = a;
  final $display();
  generate endgenerate
  specify endspecify
endmodule
