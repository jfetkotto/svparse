
module t;
  function int unsigned foo(input int unsigned n);
    foo = 1;
    while (n != 0) begin
      n = n + 1;
    end
  endfunction

  initial begin
    while (foo(1) != 1) begin end
  end
endmodule
