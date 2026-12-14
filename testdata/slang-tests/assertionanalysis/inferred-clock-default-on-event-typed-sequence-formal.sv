
module m;
    logic c1, c2, a, b;
    sequence se(event ck = $inferred_clock); @ck a ##1 b; endsequence
    sequence su(ck = $inferred_clock); @ck a ##1 b; endsequence
    A1: assert property (@(posedge c1) a ##2 su);
    A2: assert property (@(posedge c1) a ##2 se);
    A3: assert property (@(posedge c1) a ##2 se(posedge c2));
endmodule
