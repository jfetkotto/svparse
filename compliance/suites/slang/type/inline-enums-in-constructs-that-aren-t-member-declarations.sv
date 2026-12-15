
class B #(int p = 1); endclass
interface class I #(type T = int); endclass

class C extends B #($bits(enum { C1 })) implements I #(enum { C2 });
    rand int x;
    int a[2];
    constraint c1 { x == $bits(enum { C3 }); }
    constraint c2 { x dist { $bits(enum { C4 }) := 1 }; }
    constraint c3 { if (x == $bits(enum { C5 })) x == 1; }
    constraint c4 { foreach (a[i]) a[i] == $bits(enum { C6 }); }
    constraint c5;
endclass

constraint C::c5 { x == $bits(enum { C7 }); }

module s #(int p = 1); endmodule

module top;
    localparam int p = 1;
    int x;
    logic clk, q;

    if (p == 2) begin : a end
    else if (p == $bits(enum { G1 }) - 31) begin : b
        localparam int ok = 1;
    end

    if (p == 1) $info($bits(enum { G2 }));

    case (p)
        2: begin : c end
        $bits(enum { G3 }) - 31: begin : d end
    endcase

    (* foo = $bits(enum { A1 }) *) wire w;
    s #($bits(enum { A2 })) i1();
    s i2[$bits(enum { A3 })]();

    struct packed { logic a; } [$bits(enum { D1 }) - 1:0] sp;
    union packed { logic a; bit b; } [$bits(enum { D2 }) - 1:0] up;

    covergroup cg;
        option.weight = $bits(enum { O1 });
        type_option.goal = $bits(enum { O2 });
        coverpoint x;
    endgroup

    clocking cb @(posedge clk);
        input #($bits(enum { K1 })) q;
    endclocking

    C o;
    initial begin
        randsequence(main)
            main : repeat($bits(enum { R1 })) a;
            a : if ($bits(enum { R2 })) b else b;
            b : case (x) $bits(enum { R3 }): d; default: d; endcase;
            d : e($bits(enum { R4 }));
            e(int i) : { x = i; };
        endsequence

        void'(o.randomize with { x == $bits(enum { R5 }); });

        if (x matches 1 &&& x > $bits(enum { M1 })) x = 1;
    end
endmodule

bind top s #($bits(enum { B1 })) i3();
