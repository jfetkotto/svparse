
module m;
    int q[$];
    string s;
    initial begin
        q.pop_front(1);    // too many args
        q.push_back();     // too few args
        q.insert();        // too few args (needs 2)
        q.insert(3.5, 1);  // real index is converted
        q.delete(1, 2);    // too many args
        q.delete(3.5);     // real index is converted
        q.delete(s);       // not convertible
    end
endmodule
