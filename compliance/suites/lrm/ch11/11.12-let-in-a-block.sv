// lrm: 11.12
// expect: pass
// A let declaration is a block_item_declaration (Annex A.2.8), so a
// sequential block and a subroutine body may declare one.
module m;
  logic [7:0] a, r;
  function automatic logic [7:0] f(logic [7:0] x);
    let twice(y) = y + y;
    return twice(x);
  endfunction
  initial begin : blk
    let inc(x) = x + 1;
    let k = 5;
    r = inc(a) + k + f(a);
  end
endmodule
