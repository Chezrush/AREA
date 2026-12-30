import { jest } from '@jest/globals';

// No provider in the tests of a screen: the library gives fixed insets.
jest.mock(
  'react-native-safe-area-context',
  () => jest.requireActual<{ default: object }>('react-native-safe-area-context/jest/mock').default,
);
