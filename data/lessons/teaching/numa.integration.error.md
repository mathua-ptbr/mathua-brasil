# Limites de erro para quadratura

**Erro de quadratura:** a diferença entre a estimativa de uma regra e a integral verdadeira, governada pela largura das partes e pelo tamanho da derivada relevante.

## De onde vem o erro

Uma regra de quadratura é exata para polinômios até certo grau, e seu erro é o primeiro termo que ela não consegue capturar. Para a regra do trapézio, esse termo é a segunda derivada vezes o cubo da largura; para a regra de Simpson, é a quarta derivada vezes a quarta potência da largura. A derivada indica o quanto o integrando é curvo, e a largura indica o quão bem a regra o acompanha.

## Exemplo resolvido: reduzir a largura à metade

O erro do trapézio composto é proporcional ao quadrado da largura, de modo que reduzir cada subintervalo à metade diminui o erro por um fator de quatro. O erro de Simpson composto é proporcional à quarta potência da largura, de modo que reduzi-la à metade divide o erro por dezesseis. Essas razões são a maneira mais rápida de verificar se um cálculo se comporta como sua teoria prevê.

## Usando os limites na prática

Os limites exigem uma cota para uma derivada, o que muitas vezes é a parte difícil. Quando a derivada é desconhecida, comparam-se duas estimativas com larguras diferentes e usa-se a diferença entre elas como estimativa prática do erro. Essa é a ideia por trás da integração de Romberg e de toda rotina adaptativa.
