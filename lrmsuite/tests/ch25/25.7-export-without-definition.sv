// lrm: 25.7.3
// expect: error
// kind: semantic
// error-line: 6
interface bus;
  modport m (export nosuch);
endinterface
