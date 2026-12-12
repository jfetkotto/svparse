// lrm: 8.26.6.2
// expect: error
// kind: semantic
// error-line: 9
interface class a #(parameter int P = 1);
endclass
interface class b #(parameter int P = 2);
endclass
interface class ab extends a, b;
  localparam int Q = P;
endclass
