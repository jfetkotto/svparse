
module m;
    typedef mailbox #(string) s_mbox;
    string s;
    int i;

    initial begin
        automatic s_mbox sm = new;
        sm.put("hello");
        sm.get(s);
        i = sm.num;
        i = sm.try_get(s);
        i = sm.try_peek(s);
        i = sm.try_put(s);
        sm.peek("sdf");
    end

    function void vf(); endfunction

    mailbox mb2;
    initial begin
        mb2.put(3);
        mb2.put(3.14);
        mb2.put(s);
        mb2.put(vf());
        i = mb2.try_put(vf());
    end

    typedef struct { int x; } st_t;
    int arr[4];
    int q[$];
    st_t st;
    bit [3:0][7:0] parr;
    initial begin
        mb2.put(arr);
        mb2.put(q);
        mb2.put(st);
        i = mb2.try_get(arr);
        mb2.put(parr);
        i = mb2.try_get(parr);
        mb2.put(arr[0]);
    end

    mailbox #(st_t) mb3;
    initial mb3.put(st);
endmodule
