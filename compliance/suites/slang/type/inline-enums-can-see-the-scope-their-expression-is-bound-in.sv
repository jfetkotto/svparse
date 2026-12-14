
class A;
    rand int x;
    rand int arr[3];
    extern constraint c;
    constraint d { x < $bits(enum { D1 = $bits(x) }) + D1; }
endclass

constraint A::c { x < $bits(enum { C1 = $bits(x) }) + C1; }

module m;
    A a = new;
    int r, y;
    initial begin
        r = a.randomize() with { x < $bits(enum { R1 = $bits(x) }) + R1; };
        r = a.randomize() with (x) { x < $bits(enum { R2 = $bits(x) }) + R2; };
        r = std::randomize(y) with { y < $bits(enum { R3 = $bits(y) }) + R3; };
        randsequence (main)
            main : first(1);
            void first(int n = $bits(enum { S1 = $bits(n) })) :
                if (n > $bits(enum { S2 = $bits(n) })) second else second
                := ($bits(enum { S3 = $bits(n) }) + S3);
            second : { };
        endsequence
    end

    logic clk;

    // A port connection creates an implicit net at its first use.
    sub s($bits(enum { I1 = $bits(implicit_net) }));

    int v;
    covergroup cg;
        option.weight = $bits(enum logic [1:1] { O0 }) + O0;
        cp: coverpoint v {
            bins zero = {0};
            bins one = {$bits(enum { B1 = $bits(zero) })};
            option.weight = $bits(enum logic [1:1] { O1 }) + O1;
        }
        e: coverpoint v {
            option.weight = $bits(enum { O2 = $bits(option) });
        }
        cross cp, e iff (int'($bits(enum logic [1:1] { X1 })) + int'(X1)) {
            option.weight = $bits(enum logic [1:1] { O3 }) + O3;
        }
        cp2: coverpoint v + int'($bits(enum logic [1:1] { X2 })) + int'(X2)
                iff (int'($bits(enum logic [1:1] { X3 })) + int'(X3));
        logic [int'($bits(enum logic [1:1] { X4 })) + int'(X4):0] cp3: coverpoint v;
    endgroup

    covergroup cg2 @(posedge clk iff (int'($bits(enum logic [1:1] { X5 })) + int'(X5)));
    endgroup
endmodule

module sub(input int i);
endmodule
