// lrm: 19.6.1.3 19.6
// expect: pass
// A cross's body sees CrossValType, a struct with a member per coverpoint,
// and CrossQueueType, a queue of them, and can use them to list its bins.
module m (input logic [3:0] a, b);
  covergroup cg;
    ca: coverpoint a;
    cb: coverpoint b;
    x: cross ca, cb {
      function CrossQueueType pick();
        CrossValType t;
        t.ca = 1;
        t.cb = 2;
        pick.push_back(t);
      endfunction
      bins chosen = pick();
    }
  endgroup
  cg c = new;
endmodule
