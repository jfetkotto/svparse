// lrm: 25.5
// expect: error
// kind: semantic
// error-line: 8
// Through a modport, only the members it lists are visible.
interface bus; logic req, ack; modport master (output req); endinterface
module m (bus.master b);
  initial b.ack = 1;
endmodule
module top;
  bus i ();
  m u (.b(i));
endmodule
