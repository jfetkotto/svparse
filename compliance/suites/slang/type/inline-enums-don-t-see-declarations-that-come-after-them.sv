
package p;
    localparam int X = 5;
endpackage

class A;
    rand int x;
endclass

module m;
    localparam int a = $bits(enum { W1 = X });
    import p::*;

    A obj = new;
    int r, q;
    initial begin
        r = obj.randomize() with { x < $bits(enum { R1 = 1 }); };
        q = R1;
    end

    int v;
    covergroup cg;
        cp: coverpoint v {
            bins one = {$bits(enum { B1 = 1 })};
        }
        bad: coverpoint B1;
    endgroup
endmodule
