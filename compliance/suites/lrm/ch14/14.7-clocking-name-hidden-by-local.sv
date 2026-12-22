// lrm: 14.7 23.9
// expect: pass
// A task's variable, a function's argument and a named block's variable
// named like the module's clocking block hide it there: "cb.x" is a member of
// that struct, not a clockvar.
module m (input logic clk, input logic a);
  typedef struct { logic x; logic y; } s_t;
  clocking cb @(posedge clk); input a; endclocking
  logic r;
  task automatic t;
    s_t cb;
    cb.x = 1'b0;
    r = cb.y;
  endtask
  function automatic logic f(s_t cb);
    return cb.x;
  endfunction
  initial begin : b
    s_t cb;
    cb.y = 1'b1;
    r = cb.x;
    r = f(cb);
  end
  always @(cb) r <= cb.a;
endmodule
