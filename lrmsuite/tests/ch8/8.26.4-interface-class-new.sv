// lrm: 8.26.4
// expect: error
// kind: semantic
// error-line: 11
interface class ic;
  pure virtual function void f();
endclass
module m;
  initial begin
    ic x;
    x = new;
  end
endmodule
