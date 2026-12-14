
module hint (input
	     clk,
	     clk1,
	     clk2,
	     active,
	     start,
	     request,
	     grant,
	     req,
	     gnt);
sequence d (data,en);
  (!en) ##1 data==0;
endsequence

property p1;
  @(posedge clk) disable iff(!active)
  start |-> request ##2 (grant==1);
endproperty

  assert property (p1); // property can be concatenated with logical operators
// inside property first_match , within and throughout
// checking property for multiclocked signals
  //=================================================
  // Sequence Specification Layer
  //=================================================
  sequence multi_clock_seq;
     @(posedge clk1) req  ##1  @(posedge clk2) gnt;
  endsequence

  //=================================================
  // Property Specification Layer
  //=================================================
  property multi_clock_prop;
    @ (posedge clk1)
        req |-> multi_clock_seq;
  endproperty

  //=================================================
  // Assertion Directive Layer
  //=================================================
  multi_clock_assert : assert property (multi_clock_prop);
endmodule // hint
