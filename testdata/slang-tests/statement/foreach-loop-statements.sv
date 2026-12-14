
class C;
    bit [3:0][2:1] asdf [5:1][4][1];
endclass

module m;
    C c;
    initial begin
        foreach (c.asdf[i,j,,k]) begin
            if (c.asdf[i][j][0] != 0) begin
                string s;
                s = string'(c.asdf[i][j][0][k]);
                foreach (c.asdf[a]) begin
                    automatic string t = {s, string'(c.asdf[a][i][j][0])};
                    t = {t, "asdf"};
                end
            end
        end
    end
endmodule
