
module m;
    int A[] = {1,2,3}, B[] = {2,3,5}, C[$];
    bit Compare[];

    initial begin
        A = A.map() with (item + 1); // A = {2,3,4}
        C = A.map(a) with (a + B[a.index]); // C = {4,6,9}
        Compare = A.map(a) with (a == B[a.index]); // Compare = {1,1,0}
    end
endmodule
