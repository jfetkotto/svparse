// lrm: 25.7
// expect: error
// kind: semantic
interface bus;
  modport m (import nosuch);
endinterface
