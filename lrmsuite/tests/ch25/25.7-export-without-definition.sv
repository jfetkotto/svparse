// lrm: 25.7.3
// expect: error
// kind: semantic
interface bus;
  modport m (export nosuch);
endinterface
