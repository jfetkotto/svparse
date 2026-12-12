// lrm: 3.3
// expect: pass
// A module holds ports, data, processes and instances of other modules.
module leaf (input logic a, output logic y); assign y = ~a; endmodule
module m (input logic a, output logic y);
  logic t;
  leaf u (.a(a), .y(t));
  assign y = t;
endmodule
