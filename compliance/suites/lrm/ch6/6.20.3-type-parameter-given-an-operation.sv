// lrm: 6.20.3 8.25
// expect: error
// kind: semantic
// error-line: 13, 14, 15, 16
// A call, "?:", a replication and a cast are values, whatever they name.
function automatic int cf(int a);
  return a;
endfunction
class G #(type T = int);
  T t;
endclass
module top;
  G #(.T(cf(1))) a;
  G #(.T(cf(1) ? 1 : 2)) b;
  G #(.T({2{1'b1}})) c;
  G #(.T(int'(3))) d;
endmodule
