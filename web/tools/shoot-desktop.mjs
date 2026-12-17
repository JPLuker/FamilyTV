// Screenshots of the computer app's first run. Usage: node tools/shoot-desktop.mjs http://127.0.0.1:8080 /tmp/out
import {chromium} from '@playwright/test'
const [base,out]=process.argv.slice(2)
const browser=await chromium.launch()
const page=await browser.newPage({viewport:{width:1280,height:900}})
await page.goto(base)
await page.getByLabel('Password').fill('correct horse battery staple')
await page.getByRole('button',{name:'Create account'}).click()
await page.getByRole('heading',{name:'Add a child',level:1}).waitFor()
await page.getByRole('button',{name:'Skip'}).click()
await page.getByRole('heading',{name:'Find your videos',level:1}).waitFor()
await page.waitForTimeout(500)
await page.screenshot({path:`${out}/1-where-are-your-videos.png`,fullPage:true})
await page.getByRole('button',{name:/Videos/}).first().click()
await page.waitForTimeout(800)
await page.screenshot({path:`${out}/2-pick-a-folder.png`,fullPage:true})
for(let i=0;i<4;i++){const s=page.getByRole('button',{name:'Skip'});if(await s.count())await s.click();await page.waitForTimeout(300)}
const open=page.getByRole('button',{name:'Open dashboard'});if(await open.count())await open.click()
await page.waitForTimeout(800)
await page.screenshot({path:`${out}/3-dashboard.png`,fullPage:true})
const phone=page.locator('.phone-link');if(await phone.count())await phone.screenshot({path:`${out}/4-phone-card.png`})
const card=page.locator('#computer-app');if(await card.count()){await card.locator('summary').click();await page.waitForTimeout(300);await card.screenshot({path:`${out}/5-computer-card.png`});const remove=card.getByRole('button',{name:'Remove Montessori from this computer'});if(await remove.count()){await remove.click();await page.waitForTimeout(300);await card.screenshot({path:`${out}/6-remove.png`})}}
await browser.close()
