import { generateText } from 'ai';
 
const { text } = await generateText({
  model: 'nvidia/nemotron-3.5-lightning-free',
  prompt: 'hey',
});
 
console.log(text);