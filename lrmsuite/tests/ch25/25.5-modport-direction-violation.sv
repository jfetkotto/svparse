// lrm: 25.5
// expect: error
// kind: semantic
interface bus; logic req; modport master (output req); modport slave (input req); endinterface
module s (bus.slave b);
  initial b.req = 1;
endmodule
