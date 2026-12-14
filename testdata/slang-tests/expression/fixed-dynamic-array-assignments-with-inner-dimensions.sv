
module m;
    function automatic int func(int n);
        int A[2][3:1];
        int D[3][][];
        int row[] = new[n];
        foreach (row[j]) row[j] = 10 + j;
        D[2] = new[2];
        D[2][0] = row;
        D[2][1] = row;
        A = D[2];
        return A[1][1];
    endfunction

    localparam int ok = func(3);
    localparam int bad = func(4);

    int B[2][3];
    int C[2][];
    int E[2][4];
    byte F[][];
    int G[$][3];
    initial begin
        B = C;
        C = B;
        G = C;
        B = E;
        B = F;
    end
endmodule
