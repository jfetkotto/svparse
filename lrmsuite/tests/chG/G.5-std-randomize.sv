// lrm: G.5
// expect: pass
// std::randomize randomizes variables in scope, with an optional with block.
module m;
  int n, k;
  initial begin
    if (!std::randomize(n)) $error("randomize");
    if (!std::randomize(n, k) with { n < k; }) $error("randomize with");
  end
endmodule
