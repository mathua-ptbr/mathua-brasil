# O Teorema de Bolzano-Weierstrass

**Teorema de Bolzano-Weierstrass:** toda sequência limitada de números reais tem uma subsequência convergente.

## Enunciado e precisão

Toda sequência real limitada tem uma subsequência convergente. A conclusão é um limite de subsequência, não o limite da sequência inteira, de modo que o teorema se aplica também a sequências limitadas que oscilam de forma selvagem. A limitação é essencial: uma sequência ilimitada pode escapar de toda região limitada, e nenhuma subsequência de tal escape precisa convergir. O teorema é uma das faces equivalentes da completude e costuma ser tomado como a ponte entre o quadro da ordem e o quadro topológico da reta real.

## Demonstração por bissecção

Se algum valor ocorre infinitas vezes, a subsequência constante nesse valor converge e não há nada a demonstrar. Caso contrário, bissecione um intervalo limitado que contenha infinitos termos e conserve uma metade que ainda contenha infinitos. Repetindo, obtêm-se intervalos fechados e limitados encaixados cujos comprimentos se reduzem à metade a cada passo. Pela propriedade dos intervalos encaixados, eles têm um ponto em comum, e escolher um termo de cada intervalo produz uma subsequência que converge para esse ponto. A demonstração é o método da bissecção da aula sobre intervalos encaixados em ação.

## A forma métrica

Em um espaço métrico, o análogo é que toda sequência em um espaço compacto tem uma subsequência convergente, e um espaço com essa propriedade é chamado de sequencialmente compacto. Para subconjuntos da reta real, os conjuntos compactos são exatamente os fechados e limitados, de modo que Bolzano-Weierstrass é o enunciado de que um conjunto fechado e limitado é sequencialmente compacto. Reconhecer o teorema dessa maneira permite usá-lo em qualquer espaço métrico, não apenas na reta, e é a forma usada para demonstrar critérios de compacidade mais adiante no assunto.
