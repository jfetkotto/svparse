
package p;
  class catcher;
    static function void summarize();
      top.info(1);
      top.info();
    endfunction
  endclass
  class root;
    function void info(int i = 0); endfunction
  endclass
  const root top = new;

  checker chk;
    function automatic void f(); top.info(1); endfunction
    root top = new;
  endchecker
endpackage

module top;
  initial p::catcher::summarize();
endmodule
