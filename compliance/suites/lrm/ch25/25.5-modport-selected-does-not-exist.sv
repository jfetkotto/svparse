// lrm: 25.5
// expect: error
// kind: semantic
// error-line: 7 10
// The modport named in an interface port must be declared in the interface.
interface bus; logic req; endinterface
module m (bus.nosuch b); endmodule
module top;
  bus i ();
  m u (.b(i));
endmodule
