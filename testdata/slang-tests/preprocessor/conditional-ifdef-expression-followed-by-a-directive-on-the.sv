
`define A
`define B
`define M macro_text
`ifdef (NOPE) `undef A `endif
`ifdef A a_still_defined `endif
`ifdef (A) `undef B `endif
`ifdef B b_still_defined `else b_was_undefined `endif
`ifdef (NOPE) `M `else else_text `endif
`ifdef (A) `M `endif
`ifdef (A) `ifdef NOPE inner `else inner_else `endif `endif
`ifdef (C) `resetall `endif
`ifdef (C) `resetall `endif
