
package pk;
    typedef logic [3:0] nib;
    localparam int P = 1;
endpackage

class C;
    typedef byte bt;
endclass

module top;
    typedef struct { pk::nib d; C::bt e; } S;
    localparam S A = '{pk::nib: 3, C::bt: 4};
    localparam S B = '{pk::P: 1, default: 0};
endmodule
