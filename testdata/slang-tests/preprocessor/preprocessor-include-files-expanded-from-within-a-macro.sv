
module m #(`include "inc.svh",
           parameter int INDEX = 0) ();
endmodule

`define FOO \
module n #(`include "inc.svh", \
           parameter int INDEX = 0) (); \
endmodule
`FOO
