// lrm: 5.6.3
// expect: pass
// A system task or function name is "$" and then letters, digits, "$" and
// underscores.
module m;
  initial begin
    $display("x");
    $write("y\n");
    $fdisplay(32'h8000_0001, "z");
    $finish;
  end
endmodule
