
typedef union tagged {
    struct {
        bit [4:0] reg1, reg2, regd;
    } Add;
    union tagged {
        bit [9:0] JmpU;
        struct packed {
            bit [0:1] cc;
            bit [753:191] addr;
        } JmpC;
    } Jmp;
    void Baz;
} Instr;
function automatic int f1;
    Instr e = tagged Jmp tagged JmpC '{2, 137};
    int rf[3] = '{0, 0, 1};
    if (e matches (tagged Jmp (tagged JmpC '{cc:.c,addr:.a}))
        &&& (rf[c matches (tagged Jmp (tant'(c + a);
    else
        return 1;
endfunction
