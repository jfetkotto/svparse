
module m;
    int byName[string];
    int sameKey[string];
    int dyn[];
    int q[$];
    int whole[$];
    int idx;
    struct { int tag; int byName[string]; } bag;
    int fixed[2];

    always_comb begin
        byName["out"] = 1;
        sameKey["out"] = 1;
        dyn[1] = 1;
        q[idx] = 1;
        whole = {};
        bag.byName["out"] = 1;
        bag.tag = 1;
        fixed[1] = 1;
    end

    initial begin
        byName["in"] = 1;
        sameKey["out"] = 1;
        dyn[2] = 1;
        q[0] = 1;
        whole[0] = 1;
        bag.byName["in"] = 1;
        bag.tag = 1;
        fixed[1] = 1;
    end
endmodule
