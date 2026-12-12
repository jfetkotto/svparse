// lrm: 25.5
// expect: error
// kind: semantic
// error-line: 8
// A member listed as an input of the modport cannot be written through it.
interface bus; logic req; modport master (output req); modport slave (input req); endinterface
module s (bus.slave b);
  initial b.req = 1;
endmodule
module top;
  bus i ();
  s u (.b(i));
endmodule
