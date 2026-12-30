# Limites Iterados

**Limites iterados:** os limites tomados fixando-se uma variável e depois deixando a outra variar; eles podem discordar entre si e discordar do limite duplo.

## Duas maneiras de tomar um limite

Uma função de duas variáveis tem três limites de interesse em um ponto: o limite duplo, em que ambas as variáveis se aproximam juntas, e os dois limites iterados, em que uma variável é fixada e a outra varia primeiro e depois a primeira varia. Cada um é um limite legítimo, e eles não precisam coincidir. O limite duplo é o mais forte: ele controla a função ao longo de todos os caminhos até o ponto, de modo que, se existir, força ambos os limites iterados a existir e a serem iguais a ele.

## O contraexemplo clássico

A função que é o produto das duas variáveis dividido pela soma de seus quadrados mostra a diferença. Ao longo de qualquer eixo o quociente é zero, então ambos os limites iterados são zero e coincidem entre si. Ao longo da diagonal o quociente é um meio, então caminhos diferentes até a origem dão limites diferentes e o limite duplo não existe. A coincidência dos limites iterados, portanto, não é suficiente para concluir que o limite duplo existe, que é a armadilha que este exemplo expõe.

## A ordem de integração

O mesmo problema explica por que mudar a ordem de integração em uma integral dupla imprópria pode mudar a resposta. O teorema de Fubini diz que, para um integrando não negativo, ou para um absolutamente integrável, a ordem não importa, então, quando as duas integrais iteradas discordam, o integrando não deve ser absolutamente integrável. Os limites iterados e as integrais iteradas levantam a mesma questão, e a resposta em ambos os casos é que a condição forte compra o direito de rearranjar.
