// lrm: 25.5
// expect: error
// kind: semantic
// error-line: 5
interface bus; logic req; modport a (input req); modport a (output req); endinterface
