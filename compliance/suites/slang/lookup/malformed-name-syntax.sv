
module m;

    always_comb $unit;
    always_comb $root;
    always_comb local;
    always_comb this;
    always_comb super;
    always_comb unique;
    always_comb and;
    always_comb or;
    always_comb xor;
    always_comb new;

    always_comb asdf.$root.$unit;
    always_comb xor.xor;

    struct { logic a; logic b; } blah;
    always_comb blah.$unit;

endmodule
