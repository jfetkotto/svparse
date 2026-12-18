// lrm: 8.24
// expect: error
// kind: semantic
// error-line: 10
// A prototype argument with no name has nothing to match by name, but its
// type and direction still have to match the declaration.
class C;
  extern function void f(input int, logic);
endclass
function void C::f(output int a, logic b); endfunction
module m; endmodule
