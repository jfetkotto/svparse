// lrm: 13.4.2 9.2.2.2 27.4
// expect: error
// kind: semantic
// error-line: 12
// f is declared once, outside the loop, and called by a process of each block.
module top;
  int a, b [2];
  function int f(int a);
    f = a + 1;
  endfunction
  for (genvar g = 0; g < 2; g++) begin : l
    always_comb b[g] = f(a);
  end
endmodule
