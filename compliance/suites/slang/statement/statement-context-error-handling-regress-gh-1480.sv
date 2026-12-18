
module mm;
    struct {
        bit [4:0] reg1, reg2, regd;
    } Add;
    union tagged {
        bit [9:0] JmpU;
        struct packed {
            bit [0:1] cc;
            bit [1667:1539] addr;
        } JmpC;
    } Jmp;
    void Baz;
} Instr;

function automatic int f1;
    if (e matches (tagged Jmp (tagged JmpC '{cc:.c,addr:.a}))
        &&& (rf[c] % 0))
        return int'(c + a);
    else
 CH_STX: :[[INE-1]]:72: unction automatic int f2;
    Instr e = tagged Jmp tagged JmpC '{2, 137};
    int rf[3] = '{0, 0, 1};
    int i = 1;
    struct { int a; real b; } asdf = '{1, 3.14};
    case (e) matches
        tagged Jmp tagged JmpC '{.a, .b} &&& rf[2] == 1: return int'(a + b & unsigned'(i));
endfunction

