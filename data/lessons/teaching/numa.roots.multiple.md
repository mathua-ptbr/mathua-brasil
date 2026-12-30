# Raízes múltiplas e Newton modificado

**Raiz múltipla:** uma raiz na qual a função e algumas de suas derivadas se anulam, na qual a iteração de Newton comum desacelera para convergência linear.

## Contando a multiplicidade

Uma raiz tem multiplicidade m quando a função e suas primeiras m menos uma derivadas se anulam nesse ponto, enquanto a m-ésima derivada não se anula. Uma raiz simples tem multiplicidade um, uma raiz dupla tem multiplicidade dois. Próximo de uma raiz múltipla o gráfico é tangente ao eixo, e essa planicidade altera o comportamento de todos os métodos.

## Por que Newton desacelera

Em uma raiz simples a derivada é não nula e Newton converge quadraticamente. Em uma raiz de multiplicidade m maior que um a derivada também é zero, de modo que o termo quadrático que impulsiona a convergência rápida se anula e o método cai para convergência linear. Cada passo ainda reduz o erro, mas apenas pelo fator fixo um menos um sobre m.

## A iteração modificada

Multiplicar o passo de Newton pela multiplicidade m restaura a convergência quadrática quando m é conhecido. Quando m é desconhecido, ele pode ser estimado a partir da razão entre valores sucessivos da função. A alternativa é aplicar Newton à função dividida por sua derivada, que tem uma raiz simples onde quer que a original tivesse uma raiz múltipla.
