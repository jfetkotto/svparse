// lrm: 19.4 19.4.1
// expect: pass
module m;
  class C;
    logic [3:0] v;
    covergroup cg;
      coverpoint v;
    endgroup
    function new(); cg = new; endfunction
  endclass
  class D;
    logic [3:0] v;
    covergroup cg (int n) @(posedge v[0]);
      coverpoint v { bins b = {n}; }
    endgroup
    function new(int n); cg = new(n); endfunction
  endclass
  class E extends C;
    covergroup extends cg;
      coverpoint v { bins lo = {[0:3]}; }
    endgroup
  endclass
endmodule
