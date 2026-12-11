// lrm: 18.5.12
// expect: pass
module m;
  class Node;
    rand int v;
    rand Node next;
    constraint c { (next != null) -> (v < next.v); }
    constraint d { if (next != null) v < next.v; }
  endclass
endmodule
