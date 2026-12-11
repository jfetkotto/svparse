// lrm: 25.5
// expect: error
// kind: semantic
interface bus; logic req; endinterface
module m (bus.nosuch b); endmodule
