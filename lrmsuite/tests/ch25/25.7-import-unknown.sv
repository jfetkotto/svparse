// lrm: 25.7
// expect: error
// kind: semantic
// error-line: 6
interface bus;
  modport m (import nosuch);
endinterface
