
function void void_fn;
endfunction

module m;
  initial begin
    $sformatf("%p", void_fn());
  end
endmodule
