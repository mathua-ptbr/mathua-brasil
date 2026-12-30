# Troca de limites

**Troca de limites:** a passagem de um limite por uma derivada, uma integral ou um segundo limite; é válida sob convergência uniforme e falha em geral sem ela.

## Quais trocas exigem cuidado

Muitas operações em análise são elas próprias limites, e perguntar se dois limites podem ser tomados em qualquer ordem é perguntar se eles comutam. A derivação é a delicada: a derivada do limite não precisa ser o limite das derivadas, mesmo quando as funções convergem em todos os pontos. A integração e a continuidade são mais tolerantes sob convergência uniforme. A lição geral é que uma troca de limites exige uma hipótese mais forte que a convergência pontual, e a convergência uniforme a fornece para integrais, continuidade e, com a série das derivadas, para a derivação.

## Troca da integral

Se uma sequência de funções integráveis converge uniformemente em um intervalo fechado e limitado, então as integrais convergem para a integral do limite. A razão é que o erro entre cada função e o limite é limitado pelo erro uniforme ao longo de todo o intervalo, e a integral de uma constante em um intervalo limitado é a constante vezes o comprimento. A convergência pontual não fornece tal limitação, de modo que o limite das integrais pode diferir da integral do limite, e o contraexemplo padrão é um pico alto e estreito deslizando em direção a um extremo.

## Derivação de uma série

Para derivar uma série de funções termo a termo, não basta que a série original convirja uniformemente; a série das derivadas deve convergir uniformemente. Quando isso ocorre, a derivada da soma é a soma das derivadas, porque o teorema do valor médio permite controlar o quociente de diferenças da série original pela série das derivadas. Esta é a hipótese mais limpa para derivar uma série de potências dentro de seu raio, e é por isso que as séries de potências se comportam tão bem.
