// lrm: 18.12 18.12.1
// expect: pass
module m;
  int a, b;
  bit [7:0] v;
  int ok;
  initial begin
    ok = std::randomize(a);
    ok = std::randomize(a, b);
    ok = std::randomize(a) with { a > 0; a < 10; };
    ok = std::randomize(v) with { v inside {[1:5]}; };
    void'(std::randomize(a, b) with { a < b; });
    ok = randomize(a);
    ok = std::randomize();
  end
endmodule
