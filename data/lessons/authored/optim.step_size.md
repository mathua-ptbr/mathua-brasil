# Tamanho do passo e convergência

O tamanho do passo controla o quanto a descida do gradiente avança. Muito pequeno e o progresso é lento; muito grande e as iteradas oscilam ou divergem. Para uma função quadrática existe um intervalo exato de tamanhos estáveis, e uma escolha natural dentro dele, o que torna o compromisso quantitativo em vez de uma questão de preferência.

## Testando um tamanho de passo

Em uma função quadrática com curvatura, a iteração é estável exatamente quando o tamanho do passo está abaixo do dobro do inverso da maior curvatura. A convergência mais rápida para uma função quadrática simples usa o inverso da curvatura e, para uma função quadrática geral, o inverso do maior autovalor. Testar um tamanho proposto significa compará-lo com esse limite.

## Contando iterações

Para uma função quadrática, o erro se contrai por um fator fixo a cada passo, de modo que o número de passos necessários para atingir uma tolerância decorre de um logaritmo. Se o fator de contração é r, o número de iterações é o logaritmo da razão de tolerância dividido pelo logaritmo de r. Contar dessa forma mostra por que um problema mal condicionado é lento mesmo com um tamanho perfeitamente escolhido.

## Escolhendo um passo estável

Um passo estável para uma curvatura desconhecida pode ser obtido por uma busca linear, que reduz o tamanho até que se observe decréscimo. Um passo fixo só é seguro quando se conhece um limite para a curvatura. As duas estratégias diferem naquilo que pressupõem, e um método que relata divergência geralmente não tinha nem um limite nem uma busca.

O tamanho do passo é onde mora a estabilidade. Compreender o caso quadrático fornece a referência à luz da qual a busca com retrocesso e as buscas lineares exatas podem ser interpretadas.
