// Run against the local Compose stack. Every run creates its own standard game.
const path = require("node:path");
const { chromium } = require(require.resolve("playwright", {paths:[__dirname,path.join(process.execPath,"..","..")]}));
const assert = require("node:assert/strict");
const readline = require("node:readline/promises");
const { setTimeout: delay } = require("node:timers/promises");

async function run() {
  const headless=process.argv.includes("--headless");
  const step=process.argv.includes("--step");
  if(step && (!process.stdin.isTTY || headless))throw Error("--step requires an interactive terminal and a visible browser.");
  const browser=await chromium.launch({
    channel:process.env.BROWSER_CHANNEL || "msedge",
    headless,
    slowMo:headless?0:300,
  });
  const page=await browser.newPage({viewport:{width:1450,height:1000}});
  const prompt=step?readline.createInterface({input:process.stdin,output:process.stdout}):null;
  async function checkpoint(label,ms=500){
    if(prompt)await prompt.question(label+" [Enter to continue] ");
    else if(!headless)await delay(ms);
  }
  try {
    const button = name => page.getByRole("button",{name,exact:true});
    // A sea's bounding-box center can be on land. Click a visible interior pixel.
    async function province(id) {
      const region = page.locator('[data-province="'+id+'"]');
      await region.scrollIntoViewIfNeeded();
      const point = await region.evaluate(node => {
        const r=node.getBoundingClientRect();
        for(let y=Math.max(1,r.top+2);y<Math.min(innerHeight,r.bottom);y+=3)
          for(let x=Math.max(1,r.left+2);x<Math.min(innerWidth,r.right);x+=3)
            if(document.elementFromPoint(x,y)===node)return {x,y};
      });
      assert.ok(point,"No visible interior for "+id);
      await page.mouse.click(point.x,point.y);
    }
    await page.goto("http://localhost:5173");
    await button("Create standard game").click();
    await page.getByRole("link",{name:"Open France seat"}).waitFor();
    const admin=page.url();
    console.log("New test game:",admin);
    const seats=await page.locator(".seat-list a").evaluateAll(nodes=>nodes.map(n=>({name:n.textContent,url:n.href})));
    assert.equal(seats.length,7);
    page.setDefaultTimeout(8000);
    const scenario=require("./solo-scenario.cjs");
    const provinceId=async name=>(await page.locator('[data-province="l_'+name+'"]').count()?"l_":"s_")+name;
    async function unit(name,acting=false){
      const id=await provinceId(name);
      return page.locator('[data-slot^="'+id+'_"]'+(acting?'[pointer-events="all"]':'')).first();
    }
    for(const [phase,orders] of scenario){
      await page.goto(admin);
      assert.match(await page.locator(".phase").innerText(),new RegExp(phase,"i"));
      console.log(phase);
      const phaseNumber=Number((await page.locator(".atlas-tools span").first().innerText()).match(/Phase (\d+)/)[1]);
      for(const [name,sequence] of Object.entries(orders)){
        const seat=seats.find(s=>s.name==="Open "+name+" seat");
        await page.goto(admin);
        await page.goto(seat.url);
        await page.getByRole("heading",{name,exact:true}).waitFor();
        assert.equal(await page.locator("[data-order]").count(),0);
        for(const order of sequence.split(" ")){
          const label=phase+" · "+name+" · "+order;
          console.log(" ",name,order);
          if(order.startsWith("+")){
            const [site,type]=order.slice(1).split(":");
            await province(await provinceId(site));
            await checkpoint(label+" · select build site");
            await button("Build "+type).click();
          }else if(order.startsWith("-")){
            await (await unit(order.slice(1),true)).click();
          }else{
            const [source,...args]=order.split(/[>:]/);
            const special={mvc:"move via convoy",convoy:"convoy",support:"support move"}[args[0]];
            await (await unit(source,true)).click();
            await checkpoint(label+" · select unit");
            await button(phase.includes("retreats")?"retreat":special||"move").first().click();
            if(args.length===3)await (await unit(args[1],true)).click();
            const target=special?args.at(-1):args[0];
            if(args[1]==="nc")await page.locator('[data-tag="l_spain_c1"]').click();
            else await province(await provinceId(target));
          }
          await checkpoint(label+" · draft");
        }
        const panel=page.getByLabel(phase.includes("adjustments")?"Map adjustments":"Map orders",{exact:true});
        await panel.getByRole("button",{name:"Submit orders",exact:true}).click();
        await panel.getByText("Orders submitted.",{exact:true}).waitFor();
        await checkpoint(phase+" · "+name+" submitted");
      }
      await page.goto(admin);
      for(const action of ["Lock input","Start resolution","Resolve and reveal"]){
        await button(action).click();
        if(action!=="Resolve and reveal")await checkpoint(phase+" · "+action);
      }
      await page.getByRole("heading",{name:"Resolved orders: phase "+phaseNumber,exact:true}).waitFor();
      await page.locator(".atlas").first().scrollIntoViewIfNeeded();
      const gameId=new URL(admin).searchParams.get("game");
      const api="http://localhost:8080/admin/games/"+gameId;
      const headers={"X-Local-Admin":"1"};
      const view=await (await page.request.get(api,{headers})).json();
      const expectedOrders=Object.values(orders).reduce((total,sequence)=>total+sequence.split(" ").length,0);
      assert.equal(view.result.orders.length,expectedOrders,"Missing or extra resolved orders in "+phase);
      for(const o of view.result.orders){
        const bounce=(phase==="Spring movement 1901" && ["l_vienna_l","l_warsaw_l"].includes(o.source)) ||
          (phase==="Fall movement 1901" && o.source==="l_bulgaria_l");
        assert.equal(o.outcome==="succeeded",!bounce,JSON.stringify(o));
      }
      if(phase===scenario.at(-1)[0]){
        await page.getByRole("heading",{name:/France wins a solo victory/i}).waitFor();
        assert.equal(view.seats.find(s=>s.name==="France").centers.length,18);
        assert.equal(await button("Open next phase").count(),0);
        assert.equal((await page.request.post(api+"/phases/"+phaseNumber+"/open-next",{headers})).status(),409);
        await page.getByRole("heading",{name:/France wins a solo victory/i}).scrollIntoViewIfNeeded();
        console.log("PASS: France wins with 18 centers:",admin);
      }else{
        await checkpoint(phase+" · resolved",1800);
        await button("Open next phase").click();
        await button("Lock input").waitFor();
      }
    }
    if(!headless && !page.isClosed()){
      console.log("Close the browser tab to end the run.");
      await page.waitForEvent("close",{timeout:0});
    }
  } catch(error){
    if(!headless && !page.isClosed()){
      console.error(error.message);
      console.log("Test stopped. Inspect the browser, then close its tab.");
      await page.waitForEvent("close",{timeout:0});
    }
    throw error;
  } finally {
    prompt?.close();
    await browser.close();
  }
}
run().catch(error=>{console.error(error.message);process.exitCode=1});
