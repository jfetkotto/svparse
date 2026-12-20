// lrm: 8.25 6.22.1
// expect: error
// kind: semantic
// error-line: 12
// top: top
// The typedefs t_t of modules A and B are different types (6.22.1), so
// box #(t_t) is a different specialization in each (8.25), and the body is
// checked for both: an unpacked array cannot be assigned to an int (7.6),
// whichever of A and B is instantiated first.
class box #(type T = logic);
  T v;
  function void f(); int k; k = v; endfunction
endclass
module A; typedef logic [7:0] t_t; box #(t_t) b; endmodule
module B; typedef int t_t [2]; box #(t_t) b; endmodule
module top; A ua(); B ub(); endmodule
