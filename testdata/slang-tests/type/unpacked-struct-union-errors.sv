
interface I; endinterface

module m;
    struct signed { int i; } s1;
    struct { int i; } [3:0] s2;
    union unsigned { int j; } u1;
    union { int i; } [3:0] u2;
    union { virtual interface I i; int j[]; } u3;
    struct tagged { int i; } s3;
endmodule
