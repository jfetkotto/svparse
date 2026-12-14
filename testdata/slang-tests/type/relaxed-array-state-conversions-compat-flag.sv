
module m;
    typedef struct { logic [3:0] a; } ls_t;
    typedef struct { bit [3:0] a; } bs_t;
    typedef enum logic [3:0] { E0, E1 } le_t;
    typedef logic [3:0] l4arr_t[2];

    task automatic read_counters(output logic [63:0] values[32]);
        foreach (values[i]) values[i] = '0;
    endtask
    task automatic take_in(input logic [3:0] v[2]); endtask
    task automatic take_ref(ref logic [3:0] v[2]); endtask
    function automatic l4arr_t get_arr; return '{4'h1, 4'h2}; endfunction

    bit [63:0] counters[32];
    logic [3:0] l4[2];
    bit [3:0] b4[2];
    bit [3:0] b4x3[3];
    bit [3:0] b4d[];
    bit [3:0] b4q[$];
    bit [3:0] b4_2d[2][2];
    logic [3:0] l4_2d[2][2];
    bit [3:0] aab[int];
    logic [3:0] aal[int];
    logic [3:0] aal_s[string];
    logic signed [3:0] ls4[2];
    int i2[2];
    logic [31:0] l32[2];
    bit [7:0] b8[1];
    logic [1:0] l2[4];
    bs_t bsa[2];
    ls_t lsa[2];
    le_t lea[2];
    logic [7:0] pk8;

    initial begin
        // These are allowed.
        read_counters(counters);
        b4 = l4;
        l4 = b4;
        take_in(b4);
        b4 = get_arr();
        b4d = l4;
        b4q = l4;
        b4_2d = l4_2d;
        aab = aal;

        // These are not.
        aab = aal_s;
        ls4 = b4;
        i2 = l32;
        b8 = l2;
        b4x3 = l4;
        bsa = lsa;
        lea = l4;
        b4 = pk8;
        take_ref(b4);
    end
endmodule
