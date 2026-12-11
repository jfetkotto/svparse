// lrm: 15.5 15.5.1 15.5.2 15.5.3
// expect: pass
module m;
  event e, f;
  event arr [2];
  int n;
  initial begin
    -> e;
    ->> e;
    #1 ->> f;
    @e;
    @(e);
    wait (e.triggered);
    wait (e.triggered == 1);
    n = e.triggered;
    -> arr[0];
    @arr[1];
    @(e or f);
    ->> #5 e;
  end
endmodule
