#import <Foundation/Foundation.h>
#import <CoreWLAN/CoreWLAN.h>

// The go side of things expects frequencies.
int chan2freq(int channel) {
    if(channel <= 13){ 
        return ((channel - 1) * 5) + 2412;
	} else if(channel == 14) {
		return 2484;
	} else if(channel <= 173) {
		return ((channel - 7) * 5) + 5035;
	} else if(channel == 177) {
		return 5885;
	}
    return 0;
}

const char *GetSupportedFrequencies(const char *iface) {
    @autoreleasepool {
        NSString *interfaceName = [NSString stringWithUTF8String:iface];
        CWInterface *interface = [[CWWiFiClient sharedWiFiClient] interfaceWithName: interfaceName];
        if (!interface) {
            NSLog(@"failed to serialize get interface by nmae: %@", interfaceName);
            return NULL;
        }

        NSSet *supportedChannels = [interface supportedWLANChannels];
        NSMutableArray *frequencies = [NSMutableArray arrayWithCapacity:[supportedChannels count]];

        for (CWChannel *channel in supportedChannels) {
            // The go side of things expects frequencies.
            [frequencies addObject:@(chan2freq(channel.channelNumber))];
        }   

        NSError *error = nil;
        NSData *jsonData = [NSJSONSerialization dataWithJSONObject:frequencies options:0 error:&error];
        if (!jsonData) {
            NSLog(@"failed to serialize frequencies: %@", error);
            return NULL;
        }

        NSString *jsonString = [[NSString alloc] initWithData:jsonData encoding:NSUTF8StringEncoding];
        return strdup([jsonString UTF8String]);
    }
}

// Returns NULL on success, or a malloc'd error message the caller must free.
const char *SetInterfaceChannel(const char *iface, int channel) {
    @autoreleasepool {
        NSString *interfaceName = [NSString stringWithUTF8String:iface];
        CWInterface *interface = [[CWWiFiClient sharedWiFiClient] interfaceWithName: interfaceName];
        if (!interface) {
            return strdup([[NSString stringWithFormat:@"interface %@ not found", interfaceName] UTF8String]);
        }

        NSError *error = nil;
        NSSet *supportedChannels = [interface supportedWLANChannels];
        for (CWChannel * channelObj in supportedChannels) {
            // it looks like we can't directly build a CWChannel object anymore
            if ([channelObj channelNumber] == channel) {
                // not permitted while associated to a network
                if (![interface setWLANChannel:channelObj error:&error]) {
                    NSString *reason = error ? [error localizedDescription] : @"unknown error";
                    return strdup([[NSString stringWithFormat:@"%@ (is it connected to a WiFi network?)", reason] UTF8String]);
                }
                return NULL;
            }
        }

        return strdup([[NSString stringWithFormat:@"channel %d not supported", channel] UTF8String]);
    }
}