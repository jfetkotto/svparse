
module m;
    typedef enum {RED, GREEN, BLUE} color_t;
    typedef enum {X1, X2} other_t;
    color_t c;
    covergroup cg;
        color_t c1: coverpoint c {
            bins b1 = {1};
            bins b2 = {RED, 2};
            bins b3 = {X2};
            bins b4 = {[GREEN:$]};
            bins t1 = (RED => 1 => [0:2]);
        }
    endgroup
    cg cg_inst = new;
endmodule
