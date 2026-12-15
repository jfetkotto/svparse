
module m;
  property p1;
    @(posedge clk) a[*2] |-> ((##[1:3] c) or (d |=> e));
  endproperty

  property p2;
    a ##1 (b || c)[->1] |->
      if (b)
        (##1 d |-> e)
      else // c
        f ;
  endproperty

  property p3;
    (a + b) -> c;
  endproperty

  property p4;
    @(posedge clk) (valid, x = in) |-> ##4 (out == x + 4);
  endproperty
endmodule
