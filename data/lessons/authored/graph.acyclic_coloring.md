# Coloração acíclica

Uma coloração acíclica é própria e cada duas classes de cores induzem uma floresta.

## A definição

Uma coloração própria é acíclica quando a união de quaisquer duas classes de cores é uma floresta. De forma equivalente, nenhum ciclo usa apenas duas cores.

## A cota

Todo grafo de grau máximo \(\Delta\) tem uma coloração acíclica com \(O(\Delta^{4/3})\) cores, e as melhores cotas atuais estão próximas dessa ordem. Árvores e grafos completos ficam nos dois extremos.

## Valores básicos

Uma árvore tem número cromático acíclico dois, porque duas cores já dão uma floresta. O grafo completo \(K_n\) precisa de \(n\) cores, já que quaisquer duas classes se encontram em no máximo uma aresta. Um ciclo \(C_n\) precisa de três cores.

Para verificar seu entendimento, faça uma coloração própria, enuncie a cota de grau e colore uma árvore.

Proibir ciclos bicromáticos é muito mais forte do que proibir arestas monocromáticas.

Cada seção acima fornece o raciocínio para uma família de exercícios, então resolva um exemplo numérico de cada uma antes de seguir adiante. Escreva o primeiro passo de cada exemplo antes de calcular o valor final, porque o corretor verifica o número, mas o método é o que o próximo conceito pressupõe. Se um exemplo se recusar a se resolver, redesenhe-o com coeficientes menores e confira o sinal de cada termo; a aritmética nessas famílias é exata, então uma divergência significa um sinal ou uma ordem de operações, não uma aproximação.
