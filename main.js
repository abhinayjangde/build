import { generateText } from 'ai';

const { text } = await generateText({
  model: 'vmc/codebhaiya-1',
  prompt: 'hey',
});

console.log(text);