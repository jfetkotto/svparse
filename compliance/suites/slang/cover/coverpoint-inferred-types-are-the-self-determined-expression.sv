
module t;
    typedef enum {RED, GREEN, BLUE} color_t;
    color_t c;
    logic [0:7] y;
    bit [3:0] q;
    byte b;

    covergroup cg;
        cp: coverpoint c {
            bins named[] = cp with (item.name() != "BLUE");
        }
        X: cross y, q, c;
        B: coverpoint b;
    endgroup
endmodule
