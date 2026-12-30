# Cortes multiway

Um corte multiway separa um conjunto de terminais entre si, removendo o menor número possível de arestas.

## O problema

Dados os terminais \(t_1,\dots,t_k\), um corte multiway remove arestas de modo que dois terminais quaisquer não permaneçam conectados. Para \(k=2\), ele se reduz a um corte mínimo comum.

## A cota do corte isolante

Isolar cada terminal com seu próprio corte mínimo e remover todos, exceto o maior, produz um corte de custo no máximo \(2-2/k\) vezes o ótimo. A cota é justa em uma estrela cujas folhas são os terminais.

## O caso da estrela

Em uma estrela com \(k\) folhas como terminais, remover todos os \(k\) raios separa cada par a um custo \(k\). Qualquer solução precisa remover ao menos \(k-1\) arestas, de modo que a estrela é um teste útil para uma heurística.

Para verificar seu entendimento, nomeie os terminais, corte ao redor de cada terminal e conte os raios.

Separar muitos terminais de uma só vez custa mais do que um único corte, e a heurística do corte isolante limita quanto mais.

Cada seção acima fornece o raciocínio para uma família de exercícios, então resolva um exemplo numérico de cada uma antes de prosseguir. Escreva o primeiro passo de cada exemplo antes de calcular o valor final, porque o corretor verifica o número, mas o método é o que o próximo conceito pressupõe. Se um exemplo se recusar a se resolver, redesenhe-o com coeficientes menores e confira o sinal de cada termo; a aritmética nessas famílias é exata, então uma divergência indica um sinal ou uma ordem de operações, não uma aproximação.
