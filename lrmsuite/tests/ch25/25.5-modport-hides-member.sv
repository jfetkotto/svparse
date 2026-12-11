// lrm: 25.5
// expect: error
// kind: semantic
interface bus; logic req, ack; modport master (output req); endinterface
module m (bus.master b);
  initial b.ack = 1;
endmodule
