# Solucionadores lineares KKT

Um passo de Newton com restrições é um sistema linear com a matriz KKT. A matriz é simétrica e indefinida, então uma fatoração de Cholesky não se aplica e um solucionador direto deve tolerar um bloco diagonal nulo.

## Eliminação de blocos

O bloco primal é eliminado primeiro quando é invertível, o que deixa um sistema menor nos multiplicadores. Esse sistema é o complemento de Schur, e é positivo definido quando as restrições são independentes e o bloco primal é positivo definido.

## Fatoração simétrica indefinida

Uma fatoração LDL com pivoteamento simétrico trata a matriz KKT completa sem eliminação. O pivoteamento mantém a fatoração estável, e a inércia do bloco diagonal revela se a Hessiana reduzida está correta.

## Qual escolher

A eliminação de blocos é mais rápida quando o bloco primal se fatora a baixo custo e o número de multiplicadores é pequeno. A fatoração indefinida é mais robusta quando o bloco primal é singular ou as restrições são quase dependentes.

Para verificar seu entendimento, elimine o bloco primal, fatore a matriz completa e conte os multiplicadores.

A resolução KKT é o laço interno de todo método de segunda ordem com restrições, e a escolha entre eliminação e fatoração indefinida decide sua robustez.
