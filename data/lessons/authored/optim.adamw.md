# AdamW e decaimento de peso desacoplado

Adicionar decaimento de peso ao gradiente o acopla ao denominador adaptativo, de modo que o decaimento efetivo depende do histórico do gradiente. O AdamW aplica o decaimento diretamente aos parâmetros.

## Decaimento acoplado

Na forma acoplada, o termo de decaimento entra no gradiente antes do escalonamento adaptativo. Uma coordenada com um histórico de gradiente grande recebe então um decaimento que é reduzido junto com o seu gradiente.

## Decaimento desacoplado

A forma desacoplada encolhe cada parâmetro por um fator antes que o passo adaptativo seja adicionado. O decaimento é o mesmo para cada coordenada e independente das estatísticas do gradiente, que é a regularização pretendida.

## O efeito

As duas formas coincidem apenas quando o denominador adaptativo é constante. Nos demais casos, elas regularizam de maneiras diferentes, e a forma desacoplada costuma dar o encolhimento mais forte e mais previsível.

Para verificar seu entendimento, adicione decaimento ao gradiente, encolha os parâmetros e conclua que coincidem apenas quando constante.

A distinção importa porque a regularização é uma escolha de modelagem, e acoplá-la ao histórico de gradiente do otimizador faz o modelo depender de um detalhe de implementação.
