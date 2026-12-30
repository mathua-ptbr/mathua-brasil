# Crivo de Eratóstenes e o crivo de Brun

**Crivo de Eratóstenes:** Liste de 2 até \(n\) e, para cada primo \(p\), risque os múltiplos começando em \(p^2\); os sobreviventes são primos. Ele roda em tempo \(n \log \log n\). O crivo de Brun trunca a mesma ideia para provar cotas superiores, por exemplo, que os recíprocos dos primos gêmeos convergem.

## Resolvido: crivando até 30

Crive com \(p = 2, 3, 5\) (os primos até a raiz quadrada de 30):
1. Risque os múltiplos de 2 a partir de 4: 4, 6, 8, e assim por diante.
2. Risque os múltiplos de 3 a partir de 9: 9, 15, 21, e assim por diante (6 e 12 já foram riscados).
3. Risque os múltiplos de 5 a partir de 25: apenas 25 é novo; os sobreviventes são 2, 3, 5, 7, 11, 13, 17, 19, 23, 29.

Assim, 10 primos até 30 resultam de 3 passagens: o menor fator de cada composto já havia sido tratado.

## Resolvido: por que começar em p ao quadrado

Todo composto abaixo de \(p^2\) já foi riscado por um primo menor:
1. Tome \(p = 5\): candidatos abaixo de 25, como 15 ou 21, carregam um fator 3 ou menor.
2. Em geral, um composto \(m\) abaixo de \(p^2\) tem um fator primo no máximo igual à raiz quadrada de \(m\), portanto menor que \(p\).
3. Logo, começar em \(p^2\) evita trabalho redundante sem deixar lacunas.

Assim, o início em \(p^2\) é contabilidade, não um truque: os primos menores já cobriram o intervalo abaixo.

## Resolvido: a cota de Brun sobre os gêmeos

O crivo de Brun limita a contagem de primos gêmeos onde Eratóstenes supercontaria:
1. A inclusão-exclusão ingênua sobre todos os primos até 100 tem mais de 33 milhões de termos (25 primos) e é inviável.
2. Brun trunca a soma alternada após alguns termos, mantendo uma cota superior: os gêmeos até \(x\) somam no máximo cerca de \(x/(\log x)^2\) a menos de uma constante.
3. Somar essa cota mostra que os recíprocos dos primos gêmeos convergem (constante de Brun), sem decidir se os gêmeos são infinitos.

Assim, o truncamento troca exatidão por controle: uma cota superior forte o bastante para estabelecer a convergência.
